package services

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/smtp"
	"time"

	"github.com/davidxml/Mac11/internal/database"
	"github.com/davidxml/Mac11/internal/models"
)

const idempotencyLockTTL = 24 * time.Hour

type SMTPConfig struct {
	Host     string
	Port     string
	Username string
	Password string
	From     string
}

type EmailService struct {
	// CHECK: Verify the exported struct/client name in internal/database/redis.go
	// (e.g., *database.RedisClient vs *redis.Client).
	redis *database.RedisClient
	smtp  SMTPConfig
}

func NewEmailService(redisClient *database.RedisClient, smtpCfg SMTPConfig) *EmailService {
	return &EmailService{
		redis: redisClient,
		smtp:  smtpCfg,
	}
}

// HandleEvent processes a Kafka event idempotently using an atomic Redis lock.
// Returning nil instructs the Kafka consumer to commit the offset; returning an error triggers retry.
func (s *EmailService) HandleEvent(ctx context.Context, event models.Event) error {
	if err := event.Validate(); err != nil {
		log.Printf("WARN: dropping invalid event: %v", err)
		return nil
	}

	// CHECK: Verify method name and return signature in internal/database/redis.go
	// (e.g., AcquireIdempotencyLock(ctx, event.ID, idempotencyLockTTL) (bool, error)).
	acquired, err := s.redis.AcquireIdempotencyLock(ctx, event.ID, idempotencyLockTTL)
	if err != nil {
		return fmt.Errorf("acquire idempotency lock for event %s: %w", event.ID, err)
	}
	if !acquired {
		log.Printf("INFO: duplicate event %s (%s) skipped", event.ID, event.Type)
		return nil
	}

	if err := s.dispatchEmail(event); err != nil {
		// Release the lock on transient SMTP failure so Kafka redelivery can retry sending.
		// CHECK: Verify ReleaseIdempotencyLock signature in internal/database/redis.go.
		if relErr := s.redis.ReleaseIdempotencyLock(ctx, event.ID); relErr != nil {
			log.Printf("ERROR: failed to release lock for event %s: %v", event.ID, relErr)
		}
		return err
	}

	log.Printf("INFO: processed event %s (%s)", event.ID, event.Type)
	return nil
}

func (s *EmailService) dispatchEmail(event models.Event) error {
	switch event.Type {
	case models.EventUserRegistered:
		var payload models.UserRegisteredPayload
		if err := json.Unmarshal(event.Data, &payload); err != nil {
			log.Printf("WARN: malformed user.registered payload (%s): %v", event.ID, err)
			return nil // Poison pill: don't retry unparseable JSON infinitely
		}
		subject := "Welcome to Mac11"
		body := fmt.Sprintf(
			"Hi %s,\n\nWelcome to Mac11! Your account is ready to track recurring subscriptions and renewal reminders.\n\n— Mac11 Team",
			payload.Name,
		)
		return s.sendSMTP(payload.Email, subject, body)

	case models.EventSubscriptionCreated:
		var payload models.SubscriptionEventPayload
		if err := json.Unmarshal(event.Data, &payload); err != nil {
			log.Printf("WARN: malformed subscription.created payload (%s): %v", event.ID, err)
			return nil
		}
		subject := fmt.Sprintf("Subscription Added: %s", payload.Name)
		body := fmt.Sprintf(
			"Hi %s,\n\nYou're now tracking %s (%s %.2f / %s).\nNext renewal date: %s.\n\n— Mac11 Team",
			payload.UserName,
			payload.Name,
			payload.Currency,
			float64(payload.PriceMinor)/100.0,
			payload.Frequency,
			payload.RenewalDate.Format("2006-01-02"),
		)
		return s.sendSMTP(payload.UserEmail, subject, body)

	case models.EventSubscriptionRenewing:
		var payload models.SubscriptionEventPayload
		if err := json.Unmarshal(event.Data, &payload); err != nil {
			log.Printf("WARN: malformed subscription.renewing payload (%s): %v", event.ID, err)
			return nil
		}
		subject := fmt.Sprintf("Upcoming Renewal Reminder: %s", payload.Name)
		body := fmt.Sprintf(
			"Hi %s,\n\nHeads up — your %s subscription (%s %.2f / %s) renews on %s.\n\n— Mac11 Team",
			payload.UserName,
			payload.Name,
			payload.Currency,
			float64(payload.PriceMinor)/100.0,
			payload.Frequency,
			payload.RenewalDate.Format("2006-01-02"),
		)
		return s.sendSMTP(payload.UserEmail, subject, body)

	case models.EventSubscriptionCancelled:
		var payload models.SubscriptionEventPayload
		if err := json.Unmarshal(event.Data, &payload); err != nil {
			log.Printf("WARN: malformed subscription.cancelled payload (%s): %v", event.ID, err)
			return nil
		}
		subject := fmt.Sprintf("Subscription Cancelled: %s", payload.Name)
		body := fmt.Sprintf(
			"Hi %s,\n\nYour %s subscription has been marked as cancelled in Mac11.\n\n— Mac11 Team",
			payload.UserName,
			payload.Name,
		)
		return s.sendSMTP(payload.UserEmail, subject, body)

	default:
		log.Printf("WARN: unhandled event type %s (%s)", event.Type, event.ID)
		return nil
	}
}

func (s *EmailService) sendSMTP(to, subject, body string) error {
	if to == "" {
		return nil
	}

	// Local/dev fallback when SMTP credentials are not configured yet.
	if s.smtp.Host == "" || s.smtp.Port == "" {
		log.Printf("INFO: [DRY-RUN EMAIL] To=%s | Subject=%q | Body=%q", to, subject, body)
		return nil
	}

	addr := s.smtp.Host + ":" + s.smtp.Port
	msg := fmt.Appendf(
		nil,
		"From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=\"utf-8\"\r\n\r\n%s\r\n",
		s.smtp.From,
		to,
		subject,
		body,
	)

	var auth smtp.Auth
	if s.smtp.Username != "" {
		auth = smtp.PlainAuth("", s.smtp.Username, s.smtp.Password, s.smtp.Host)
	}

	if err := smtp.SendMail(addr, auth, s.smtp.From, []string{to}, msg); err != nil {
		return fmt.Errorf("send smtp email to %s: %w", to, err)
	}

	return nil
}