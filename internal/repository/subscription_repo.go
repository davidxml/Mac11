package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/davidxml/Mac11/internal/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var ErrSubscriptionNotFound = errors.New("subscription not found")

const subQueryTimeout = 5 * time.Second

type SubscriptionRepository struct {
	collection *mongo.Collection
}

func NewSubscriptionRepository(db *mongo.Database) *SubscriptionRepository {
	return &SubscriptionRepository{
		collection: db.Collection("subscriptions"),
	}
}

func (r *SubscriptionRepository) Create(ctx context.Context, sub *models.Subscription) error {
	if sub == nil {
		return errors.New("subscription cannot be nil")
	}

	queryCtx, cancel := context.WithTimeout(ctx, subQueryTimeout)
	defer cancel()
	if sub.ID.IsZero() {
		sub.ID = primitive.NewObjectID()
	}

	now := time.Now().UTC()
	sub.CreatedAt = now
	sub.UpdatedAt = now

	if _, err := r.collection.InsertOne(queryCtx, sub); err != nil {
		return fmt.Errorf("insert subscription: %w", err)
	}

	return nil
}

func (r *SubscriptionRepository) FindByID(ctx context.Context, id, userID primitive.ObjectID) (*models.Subscription, error) {
	if id.IsZero() || userID.IsZero() {
		return nil, ErrSubscriptionNotFound
	}

	queryCtx, cancel := context.WithTimeout(ctx, subQueryTimeout)
	defer cancel()

	filter := bson.M{
		"_id":  id,
		"user": userID,
	}

	var sub models.Subscription
	if err := r.collection.FindOne(queryCtx, filter).Decode(&sub); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, ErrSubscriptionNotFound
		}
		return nil, fmt.Errorf("find subscription by id: %w", err)
	}
	return &sub, nil
}

func (r *SubscriptionRepository) ListByUserID(ctx context.Context, userID primitive.ObjectID) ([]models.Subscription, error) {
	if userID.IsZero() {
		return make([]models.Subscription, 0), nil
	}

	queryCtx, cancel := context.WithTimeout(ctx, subQueryTimeout)
	defer cancel()

	opts := options.Find().SetSort(bson.D{{Key: "renewalDate", Value: 1}})
	cursor, err := r.collection.Find(queryCtx, bson.M{"user": userID}, opts)
	if err != nil {
		return nil, fmt.Errorf("list subscriptions by user: %w", err)
	}
	defer cursor.Close(queryCtx)
	subs := make([]models.Subscription, 0)
	if err := cursor.All(queryCtx, &subs); err != nil {
		return nil, fmt.Errorf("decode subscription: %w", err)
	}

	return subs, nil
}

func (r *SubscriptionRepository) Update(ctx context.Context, sub *models.Subscription) error {
	if sub == nil || sub.ID.IsZero() || sub.UserID.IsZero() {
		return ErrSubscriptionNotFound
	}

	queryCtx, cancel := context.WithTimeout(ctx, subQueryTimeout)
	defer cancel()

	sub.UpdatedAt = time.Now().UTC()

	filter := bson.M{
		"_id":  sub.ID,
		"user": sub.UserID,
	}

	res, err := r.collection.ReplaceOne(queryCtx, filter, sub)
	if err != nil {
		return fmt.Errorf("update subscription: %w", err)
	}
	if res.MatchedCount == 0 {
		return ErrSubscriptionNotFound
	}

	return nil

}

func (r *SubscriptionRepository) Delete(ctx context.Context, id, UserID primitive.ObjectID) error {
	if id.IsZero() {
		return ErrSubscriptionNotFound
	}

	queryCtx, cancel := context.WithTimeout(ctx, subQueryTimeout)
	defer cancel()

	filter := bson.M{
		"_id":  id,
		"user": UserID,
	}

	res, err := r.collection.DeleteOne(queryCtx, filter)
	if err != nil {
		return fmt.Errorf("delete")
	}
	if res.DeletedCount == 0 {
		return ErrSubscriptionNotFound
	}

	return nil
}

func (r *SubscriptionRepository) FindDueForRenewal(ctx context.Context, before time.Time) ([]models.Subscription, error) {
	queryCtx, cancel := context.WithTimeout(ctx, subQueryTimeout)
	defer cancel()

	filter := bson.M{
		"subStatus":   "active",
		"renewalDate": bson.M{"$lte": before.UTC()},
	}

	cursor, err := r.collection.Find(queryCtx, filter)
	if err != nil {
		return nil, fmt.Errorf("find subscriptions due for renewal: %w", err)
	}
	defer cursor.Close(queryCtx)

	subs := make([]models.Subscription, 0)
	if err := cursor.All(queryCtx, &subs); err != nil {
		return nil, fmt.Errorf("decode due subscriptions: %w", err)
	}

	return subs, nil
}
