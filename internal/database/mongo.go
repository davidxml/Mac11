package database

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type MongoDB struct {
	client *mongo.Client
	DB     *mongo.Database
}

// ConnectMongo initializes a MongoDB client with production timeouts,
// verifies connectivity, and returns a wrapped database handle.
func ConnectMongo(ctx context.Context, uri, dbName string) (*MongoDB, error) {
	if uri == "" {
		return nil, errors.New("mongodb URI is required")
	}
	if dbName == "" {
		return nil, errors.New("mongodb database name is required")
	}

	connectCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	clientOpts := options.Client().
		ApplyURI(uri).
		SetConnectTimeout(10 * time.Second).
		SetServerSelectionTimeout(5 * time.Second).
		SetMaxPoolSize(50)

	client, err := mongo.Connect(connectCtx, clientOpts)
	if err != nil {
		return nil, fmt.Errorf("connect mongodb: %w", err)
	}

	if err := client.Ping(connectCtx, nil); err != nil {
		// Clean up background monitoring goroutines if initial ping fails
		disconnectCtx, disconnectCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer disconnectCancel()
		_ = client.Disconnect(disconnectCtx)

		return nil, fmt.Errorf("ping mongodb: %w", err)
	}

	return &MongoDB{
		client: client,
		DB:     client.Database(dbName),
	}, nil
}

// Close cleanly disconnects the MongoDB client pool during graceful shutdown.
func (m *MongoDB) Close(ctx context.Context) error {
	if m.client == nil {
		return nil
	}
	return m.client.Disconnect(ctx)
}

// EnsureIndexes creates required unique and query indexes idempotently at startup.
func (m *MongoDB) EnsureIndexes(ctx context.Context) error {
	idxCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Enforce unique user emails at the database layer to prevent race-condition duplicates
	userEmailIdx := mongo.IndexModel{
		Keys:    bson.D{{Key: "email", Value: 1}},
		Options: options.Index().SetUnique(true),
	}
	if _, err := m.DB.Collection("users").Indexes().CreateOne(idxCtx, userEmailIdx); err != nil {
		return fmt.Errorf("create users email index: %w", err)
	}

	// Optimize listing subscriptions by user and renewal date
	subUserIdx := mongo.IndexModel{
		Keys: bson.D{
			{Key: "user", Value: 1},
			{Key: "renewalDate", Value: 1},
		},
	}
	if _, err := m.DB.Collection("subscriptions").Indexes().CreateOne(idxCtx, subUserIdx); err != nil {
		return fmt.Errorf("create subscriptions user index: %w", err)
	}

	return nil
}
