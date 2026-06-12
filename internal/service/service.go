// Package service implements the business logic for the loyalty system.
package service

import (
	"context"
	"errors"
	"fmt"
	"gophermart/internal/models"
	"gophermart/internal/repository"
	"gophermart/pkg/luhn"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

var (
	// ErrInvalidCredentials is returned when login or password don't match.
	ErrInvalidCredentials = errors.New("invalid login or password")
	// ErrInvalidOrderNumber is returned when the order number fails the Luhn check.
	ErrInvalidOrderNumber = errors.New("invalid order number")
)

// Claims defines the JWT claims structure.
type Claims struct {
	jwt.RegisteredClaims
	UserID int `json:"user_id"`
}

// Service provides methods for managing users, orders, and balances.
type Service struct {
	repo      repository.Repository
	jwtSecret []byte
}

// NewService creates a new Service instance.
func NewService(repo repository.Repository, jwtSecret string) *Service {
	return &Service{
		repo:      repo,
		jwtSecret: []byte(jwtSecret),
	}
}

// Register creates a new user and returns an authentication token.
func (s *Service) Register(ctx context.Context, login, password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("failed to hash password: %w", err)
	}

	userID, err := s.repo.CreateUser(ctx, login, string(hash))
	if err != nil {
		return "", err
	}

	return s.GenerateToken(userID)
}

// Login authenticates a user and returns an authentication token.
func (s *Service) Login(ctx context.Context, login, password string) (string, error) {
	user, err := s.repo.GetUserByLogin(ctx, login)
	if err != nil {
		return "", err
	}
	if user == nil {
		return "", ErrInvalidCredentials
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return "", ErrInvalidCredentials
	}

	return s.GenerateToken(user.ID)
}

// GenerateToken creates a new JWT for the given user ID.
func (s *Service) GenerateToken(userID int) (string, error) {
	claims := Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
		},
		UserID: userID,
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.jwtSecret)
}

// ParseToken validates a JWT and returns the associated user ID.
func (s *Service) ParseToken(tokenString string) (int, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return s.jwtSecret, nil
	})
	if err != nil {
		return 0, err
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims.UserID, nil
	}

	return 0, errors.New("invalid token")
}

// SubmitOrder validates and saves a new order for a user.
func (s *Service) SubmitOrder(ctx context.Context, number string, userID int) error {
	if !luhn.Valid(number) {
		return ErrInvalidOrderNumber
	}

	return s.repo.CreateOrder(ctx, number, userID)
}

// GetOrders retrieves all orders for a user.
func (s *Service) GetOrders(ctx context.Context, userID int) ([]models.Order, error) {
	return s.repo.GetOrdersByUserID(ctx, userID)
}

// GetBalance retrieves the current loyalty balance for a user.
func (s *Service) GetBalance(ctx context.Context, userID int) (*models.Balance, error) {
	return s.repo.GetUserBalance(ctx, userID)
}

// Withdraw processes a request to spend loyalty points.
func (s *Service) Withdraw(ctx context.Context, userID int, orderNumber string, sum float64) error {
	if !luhn.Valid(orderNumber) {
		return ErrInvalidOrderNumber
	}

	return s.repo.CreateWithdrawal(ctx, userID, orderNumber, sum)
}

// GetWithdrawals retrieves the withdrawal history for a user.
func (s *Service) GetWithdrawals(ctx context.Context, userID int) ([]models.Withdrawal, error) {
	return s.repo.GetWithdrawalsByUserID(ctx, userID)
}
