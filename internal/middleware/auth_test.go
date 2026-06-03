package middleware

import (
	"context"
	"gophermart/internal/repository"
	"gophermart/internal/service"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
)

func TestAuth(t *testing.T) {
	repo := repository.NewMockRepository()
	svc := service.NewService(repo, "secret")

	// Fixed: pass context.Background() instead of nil to satisfy linter (SA1012)
	token, _ := svc.Register(context.Background(), "user1", "pass1")

	e := echo.New()
	handler := Auth(svc)(func(c echo.Context) error {
		userID, ok := GetUserID(c)
		if !ok || userID != 1 {
			t.Errorf("Expected userID 1, got %v", userID)
		}
		return c.NoContent(http.StatusOK)
	})

	// Valid token in header
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	handler(c)
	if rec.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", rec.Code)
	}

	// Valid token in cookie
	req = httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(&http.Cookie{Name: "token", Value: token})
	rec = httptest.NewRecorder()
	c = e.NewContext(req, rec)
	handler(c)
	if rec.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", rec.Code)
	}

	// Missing token
	req = httptest.NewRequest(http.MethodGet, "/", nil)
	rec = httptest.NewRecorder()
	c = e.NewContext(req, rec)
	handler(c)
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("Expected status 401, got %d", rec.Code)
	}
}
