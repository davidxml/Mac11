package services

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/davidxml/Mac11/internal/kafka"
	"github.com/davidxml/Mac11/internal/models"
	"github.com/davidxml/Mac11/internal/repository"
	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrInvalidToken       = errors.New("invalid or expired token")
)

type AuthService struct {
	userRepo  *repository.UserRepository
	producer  *kafka.Producer
	jwtSecret []byte
	jwtTTL    time.Duration
}

func NewAuthService(
	userRepo *repository.UserRepository,
	producer *kafka.Producer,
	jwtSecret string,
	jwtTTL time.Duration,
) *AuthService {
	if jwtTTL <= 0 {
		jwtTTL = 24 * time.Hour
	}

	return &AuthService{
		userRepo:  userRepo,
		producer:  producer,
		jwtSecret: []byte(jwtSecret),
		jwtTTL:    jwtTTL,
	}
}

func (s *AuthService) SignUp(ctx context.Context, req models.SignUpRequest) (*models.User, string, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, "", fmt.Errorf("hash password: %w", err)
	}

	user := &models.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: string(hashedPassword),
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, "", err
	}

	token, err := s.generateToken(user.ID)
	if err != nil {
		return nil, "", fmt.Errorf("generate auth token: %w", err)
	}

	event, err := models.NewEvent(models.EventUserRegistered, models.UserRegisteredPayload{
		UserID: user.ID.Hex(),
		Name:   user.Name,
		Email:  user.Email,
	})
	if err != nil {
		log.Printf("WARN: failed to build user.registered event for user %s: %v", user.ID.Hex(), err)
		return user, token, nil
	}

	if err := s.producer.Publish(ctx, user.ID.Hex(), event); err != nil {

		log.Printf("WARN: failed to publish user.registered event for user %s: %v", user.ID.Hex(), err)
	}

	return user, token, nil
}

func (s *AuthService) SignIn(ctx context.Context, req models.SignInRequest) (*models.User, string, error) {
	user, err := s.userRepo.FindByEmail(ctx, req.Email)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, "", ErrInvalidCredentials
		}
		return nil, "", err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, "", ErrInvalidCredentials
	}

	token, err := s.generateToken(user.ID)
	if err != nil {
		return nil, "", fmt.Errorf("generate auth token: %w", err)
	}

	return user, token, nil
}

// ValidateToken verifies the JWT signature and expiry and extracts the user's ObjectID.
func (s *AuthService) ValidateToken(tokenString string) (primitive.ObjectID, error) {
	token, err := jwt.ParseWithClaims(tokenString, &jwt.RegisteredClaims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return s.jwtSecret, nil
	})
	if err != nil || !token.Valid {
		return primitive.NilObjectID, ErrInvalidToken
	}

	claims, ok := token.Claims.(*jwt.RegisteredClaims)
	if !ok || claims.Subject == "" {
		return primitive.NilObjectID, ErrInvalidToken
	}

	userID, err := primitive.ObjectIDFromHex(claims.Subject)
	if err != nil {
		return primitive.NilObjectID, ErrInvalidToken
	}

	return userID, nil
}

func (s *AuthService) generateToken(userID primitive.ObjectID) (string, error) {
	now := time.Now().UTC()
	claims := jwt.RegisteredClaims{
		Subject:   userID.Hex(),
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(s.jwtTTL)),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.jwtSecret)
}