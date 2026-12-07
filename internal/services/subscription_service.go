package services

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/davidxml/Mac11/internal/kafka"
	"github.com/davidxml/Mac11/internal/models"
	"github.com/davidxml/Mac11/internal/repository"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type CreateSubscriptionRequest struct {
	Name          string           `json:"name" binding:"required,min=1,max=100"`
	Currency      models.Currency  `json:"currency" binding:"required"`
	Price         int64            `json:"price" binding:"required,gt=0"`
	Frequency     models.Frequency `json:"frequency" binding:"required"`
	Category      models.Category  `json:"category" binding:"required"`
	PaymentMethod string           `json:"paymentMethod" binding:"required"`
	StartDate     time.Time        `json:"startTime"`
	RenewalDate   time.Time        `json:"renewalDate"`
}
type UpdateSubscriptionRequest struct {
	Name          *string           `json:"name"`
	Currency      *models.Currency  `json:"currency"`
	Price         *int64            `json:"price"`
	Frequency     *models.Frequency `json:"frequency"`
	Category      *models.Category  `json:"category"`
	PaymentMethod *string           `json:"paymentMethod"`
	Status        *models.SubStatus `json:"subStatus"`
	RenewalDate   *time.Time        `json:"renewalDate"`
}

type SubscriptionService struct {
	subRepo  *repository.SubscriptionRepository
	userRepo *repository.UserRepository
	producer *kafka.Producer
}

func NewSubscriptionService(
	subRepo *repository.SubscriptionRepository,
	userRepo *repository.UserRepository,
	producer *kafka.Producer,
) *SubscriptionService {
	return &SubscriptionService{
		subRepo:  subRepo,
		userRepo: userRepo,
		producer: producer,
	}
}

func (s *SubscriptionService) Create(
	ctx context.Context,
	userID primitive.ObjectID,
	req CreateSubscriptionRequest,
) (*models.Subscription, error) {
	if req.Price <= 0 {
		return nil, errors.New("price must be greater than zero")
	}

	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	startDate := req.StartDate.UTC()
	if startDate.IsZero() {
		startDate = time.Now().UTC()
	}

	renewalDate := req.RenewalDate.UTC()
	if renewalDate.IsZero() {
		renewalDate = advanceRenewalDate(startDate, req.Frequency)
	}

	sub := &models.Subscription{
		UserID:        userID,
		Name:          req.Name,
		Currency:      req.Currency,
		Price:         req.Price,
		Frequency:     req.Frequency,
		Category:      req.Category,
		PaymentMethod: req.PaymentMethod,
		Status:        models.StatusActive,
		StartDate:     startDate,
		RenewalDate:   renewalDate,
	}

	if err := sub.Validate(); err != nil {
		return nil, err
	}

	if err := s.subRepo.Create(ctx, sub); err != nil {
		return nil, err
	}

	s.publishSubscriptionEvent(ctx, models.EventSubscriptionCreated, sub, user)
	return sub, nil
}

func (s *SubscriptionService) GetByID(
	ctx context.Context,
	id, userID primitive.ObjectID,
) (*models.Subscription, error) {
	return s.subRepo.FindByID(ctx, id, userID)
}

func (s *SubscriptionService) ListByUser(
	ctx context.Context,
	userID primitive.ObjectID,
) ([]models.Subscription, error) {
	return s.subRepo.ListByUserID(ctx, userID)
}

func (s *SubscriptionService) Update(
	ctx context.Context,
	id, userID primitive.ObjectID,
	req UpdateSubscriptionRequest,
) (*models.Subscription, error) {
	sub, err := s.subRepo.FindByID(ctx, id, userID)
	if err != nil {
		return nil, err
	}

	prevStatus := sub.Status

	if req.Name != nil {
		sub.Name = *req.Name
	}
	if req.Currency != nil {
		sub.Currency = *req.Currency
	}
	if req.Price != nil {
		if *req.Price <= 0 {
			return nil, errors.New("price must be greater than zero")
		}
		sub.Price = *req.Price
	}
	if req.Frequency != nil {
		sub.Frequency = *req.Frequency
	}
	if req.Category != nil {
		sub.Category = *req.Category
	}
	if req.PaymentMethod != nil {
		sub.PaymentMethod = *req.PaymentMethod
	}
	if req.Status != nil {
		sub.Status = *req.Status
	}
	if req.RenewalDate != nil {
		sub.RenewalDate = req.RenewalDate.UTC()
	}

	if err := sub.Validate(); err != nil {
		return nil, err
	}

	if err := s.subRepo.Update(ctx, sub); err != nil {
		return nil, err
	}

	if prevStatus != models.StatusCancelled && sub.Status == models.StatusCancelled {
		if user, err := s.userRepo.FindByID(ctx, userID); err == nil {
			s.publishSubscriptionEvent(ctx, models.EventSubscriptionCancelled, sub, user)
		}
	}

	return sub, nil
}

func (s *SubscriptionService) Delete(ctx context.Context, id, userID primitive.ObjectID) error {
	return s.subRepo.Delete(ctx, id, userID)
}

// StartRenewalScheduler periodically scans for active subscriptions renewing within `lookahead`
// and publishes subscription.renewing events to Kafka before advancing their next renewal cycle.
func (s *SubscriptionService) StartRenewalScheduler(ctx context.Context, interval, lookahead time.Duration) {
	if interval <= 0 {
		interval = 1 * time.Hour
	}
	if lookahead <= 0 {
		lookahead = 48 * time.Hour
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	// Run an immediate pass on startup, then follow the ticker.
	s.processDueRenewals(ctx, lookahead)

	for {
		select {
		case <-ctx.Done():
			log.Println("INFO: stopping renewal scheduler")
			return
		case <-ticker.C:
			s.processDueRenewals(ctx, lookahead)
		}
	}
}

func (s *SubscriptionService) processDueRenewals(ctx context.Context, lookahead time.Duration) {
	cutoff := time.Now().UTC().Add(lookahead)
	dueSubs, err := s.subRepo.FindDueForRenewal(ctx, cutoff)
	if err != nil {
		log.Printf("ERROR: renewal scan failed: %v", err)
		return
	}

	for i := range dueSubs {
		sub := &dueSubs[i]

		user, err := s.userRepo.FindByID(ctx, sub.UserID)
		if err != nil {
			log.Printf("WARN: skipping renewal for sub %s (user %s not found): %v", sub.ID.Hex(), sub.UserID.Hex(), err)
			continue
		}

		s.publishSubscriptionEvent(ctx, models.EventSubscriptionRenewing, sub, user)

		// Advance RenewalDate to the next billing cycle so subsequent ticks don't re-emit the same reminder.
		sub.RenewalDate = advanceRenewalDate(sub.RenewalDate, sub.Frequency)
		if err := s.subRepo.Update(ctx, sub); err != nil {
			log.Printf("ERROR: failed to advance renewalDate for sub %s: %v", sub.ID.Hex(), err)
		}
	}
}

func (s *SubscriptionService) publishSubscriptionEvent(
	ctx context.Context,
	eventType models.EventType,
	sub *models.Subscription,
	user *models.User,
) {
	event, err := models.NewEvent(eventType, models.SubscriptionEventPayload{
		SubscriptionID: sub.ID.Hex(),
		UserID:         user.ID.Hex(),
		UserName:       user.Name,
		UserEmail:      user.Email,
		Name:           sub.Name,
		Currency:       sub.Currency,
		PriceMinor:     sub.Price,
		Frequency:      sub.Frequency,
		RenewalDate:    sub.RenewalDate,
	})
	if err != nil {
		log.Printf("WARN: failed to marshal %s event for sub %s: %v", eventType, sub.ID.Hex(), err)
		return
	}

	// CHECK: Verify your producer.Publish signature matches internal/kafka/producer.go.
	if err := s.producer.Publish(ctx, sub.UserID.Hex(), event); err != nil {
		log.Printf("WARN: failed to publish %s event for sub %s: %v", eventType, sub.ID.Hex(), err)
	}
}

func advanceRenewalDate(from time.Time, freq models.Frequency) time.Time {
	switch freq {
	case models.FrequencyDaily:
		return from.AddDate(0, 0, 1)
	case models.FrequencyWeekly:
		return from.AddDate(0, 0, 7)
	case models.FrequencyYearly:
		return from.AddDate(1, 0, 0)
	case models.FrequencyMonthly:
		fallthrough
	default:
		return from.AddDate(0, 1, 0)
	}
}
