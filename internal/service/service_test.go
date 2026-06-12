package service

import (
	"context"
	"gophermart/internal/repository"
	"testing"
)

func TestService_Register(t *testing.T) {
	repo := repository.NewMockRepository()
	svc := NewService(repo, "secret")

	token, err := svc.Register(context.Background(), "user1", "pass1")
	if err != nil {
		t.Fatalf("Register failed: %v", err)
	}
	if token == "" {
		t.Error("Register returned empty token")
	}

	userID, err := svc.ParseToken(token)
	if err != nil {
		t.Fatalf("ParseToken failed: %v", err)
	}
	if userID != 1 {
		t.Errorf("Expected userID 1, got %d", userID)
	}
}

func TestService_Login(t *testing.T) {
	repo := repository.NewMockRepository()
	svc := NewService(repo, "secret")

	_, err := svc.Register(context.Background(), "user1", "pass1")
	if err != nil {
		t.Fatalf("Register failed: %v", err)
	}

	token, err := svc.Login(context.Background(), "user1", "pass1")
	if err != nil {
		t.Fatalf("Login failed: %v", err)
	}
	if token == "" {
		t.Error("Login returned empty token")
	}

	_, err = svc.Login(context.Background(), "user1", "wrongpass")
	if err == nil {
		t.Error("Login with wrong password should fail")
	}
}

func TestService_SubmitOrder(t *testing.T) {
	repo := repository.NewMockRepository()
	svc := NewService(repo, "secret")

	// 12345678903 is a valid Luhn number
	err := svc.SubmitOrder(context.Background(), "12345678903", 1)
	if err != nil {
		t.Errorf("SubmitOrder failed: %v", err)
	}

	// Invalid Luhn
	err = svc.SubmitOrder(context.Background(), "12345678904", 1)
	if err == nil {
		t.Error("SubmitOrder with invalid Luhn should fail")
	}
}
