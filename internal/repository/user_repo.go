package repository

import (
	"context"
	"errors"
	"time"

	"github.com/davidxml/Mac11/internal/models"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// Sentinel domain errors translated from MongoDB driver errors.
// Services and handlers check these with errors.Is(...) without importing mongo.
var (
	ErrUserNotFound   = errors.New("user not found")
	ErrDuplicateEmail = errors.New("email already registered")
)

const userQueryTimeout = 5 * time.Second

type UserRepository struct {
	collection *mongo.Collection
}

// NewUserRepository binds the repository to the "users" MongoDB collection.
func NewUserRepository(db *mongo.Database) *UserRepository {
	return &UserRepository{
		collection: db.Collection("users"),
	}
}

// Create normalizes user fields, assigns timestamps/ObjectID if missing, and inserts the document.
func (r *UserRepository) Create(ctx context.Context, user *models.User) error {
	// 1. Derive a bounded context with userQueryTimeout (defer cancel())
	// 2. Normalize user.Email (strings.ToLower + strings.TrimSpace)
	// 3. Populate user.ID (if user.ID.IsZero()), user.CreatedAt, and user.UpdatedAt
	// 4. Call r.collection.InsertOne(queryCtx, user)
	// 5. If mongo.IsDuplicateKeyError(err), return ErrDuplicateEmail; otherwise wrap with fmt.Errorf
	return nil
}

// FindByEmail retrieves a single user by normalized email address.
func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	// 1. Derive a bounded context with userQueryTimeout (defer cancel())
	// 2. Normalize email and build filter: bson.M{"email": normalizedEmail}
	// 3. Decode into var user models.User via r.collection.FindOne(...).Decode(&user)
	// 4. If errors.Is(err, mongo.ErrNoDocuments), return nil, ErrUserNotFound
	return nil, nil
}

// FindByID retrieves a single user by their MongoDB ObjectID.
func (r *UserRepository) FindByID(ctx context.Context, id primitive.ObjectID) (*models.User, error) {
	// 1. Guard against id.IsZero() -> return nil, ErrUserNotFound
	// 2. Derive a bounded context with userQueryTimeout (defer cancel())
	// 3. Query with bson.M{"_id": id} and decode into var user models.User
	// 4. If errors.Is(err, mongo.ErrNoDocuments), return nil, ErrUserNotFound
	return nil, nil
}
