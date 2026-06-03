package accrual

import (
	"context"
	"encoding/json"
	"gophermart/internal/models"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClient_GetAccrual(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/orders/12345" {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(models.AccrualResponse{
				Order:   "12345",
				Status:  "PROCESSED",
				Accrual: 500,
			})
			return
		}
		if r.URL.Path == "/api/orders/999" {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if r.URL.Path == "/api/orders/429" {
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	client := NewClient(server.URL)

	resp, status, err := client.GetAccrual(context.Background(), "12345")
	if err != nil {
		t.Fatalf("GetAccrual failed: %v", err)
	}
	if status != http.StatusOK {
		t.Errorf("Expected status 200, got %d", status)
	}
	if resp.Accrual != 500 {
		t.Errorf("Expected accrual 500, got %f", resp.Accrual)
	}

	_, status, _ = client.GetAccrual(context.Background(), "999")
	if status != http.StatusNoContent {
		t.Errorf("Expected status 204, got %d", status)
	}

	_, status, _ = client.GetAccrual(context.Background(), "429")
	if status != http.StatusTooManyRequests {
		t.Errorf("Expected status 429, got %d", status)
	}
}
