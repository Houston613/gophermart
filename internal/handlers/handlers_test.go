package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"gophermart/internal/middleware"
	"gophermart/internal/models"
	"gophermart/internal/repository"
	"gophermart/internal/service"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
)

func TestHandler_Register(t *testing.T) {
	repo := repository.NewMockRepository()
	svc := service.NewService(repo, "secret")
	h := NewHandler(svc)
	e := echo.New()

	reqBody, _ := json.Marshal(models.AuthRequest{Login: "user1", Password: "password"})
	req := httptest.NewRequest(http.MethodPost, "/api/user/register", bytes.NewReader(reqBody))
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	h.Register(c)
	if rec.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", rec.Code)
	}

	req = httptest.NewRequest(http.MethodPost, "/api/user/register", bytes.NewReader(reqBody))
	rec = httptest.NewRecorder()
	c = e.NewContext(req, rec)
	h.Register(c)
	if rec.Code != http.StatusConflict {
		t.Errorf("Expected status 409, got %d", rec.Code)
	}
}

func TestHandler_SubmitOrder(t *testing.T) {
	repo := repository.NewMockRepository()
	svc := service.NewService(repo, "secret")
	h := NewHandler(svc)
	e := echo.New()

	token, _ := svc.Register(context.Background(), "user1", "password")
	userID, _ := svc.ParseToken(token)

	req := httptest.NewRequest(http.MethodPost, "/api/user/orders", bytes.NewReader([]byte("12345678903")))
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.Set(string(middleware.UserIDKey), userID)
	h.SubmitOrder(c)
	if rec.Code != http.StatusAccepted {
		t.Errorf("Expected status 202, got %d", rec.Code)
	}
}

func TestHandler_GetBalance(t *testing.T) {
	repo := repository.NewMockRepository()
	svc := service.NewService(repo, "secret")
	h := NewHandler(svc)
	e := echo.New()

	token, _ := svc.Register(context.Background(), "user1", "password")
	userID, _ := svc.ParseToken(token)

	req := httptest.NewRequest(http.MethodGet, "/api/user/balance", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.Set(string(middleware.UserIDKey), userID)
	h.GetBalance(c)
	if rec.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", rec.Code)
	}
}
