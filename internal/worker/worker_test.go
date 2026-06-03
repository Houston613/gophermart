package worker

import (
	"context"
	"encoding/json"
	"gophermart/internal/accrual"
	"gophermart/internal/models"
	"gophermart/internal/repository"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestWorker_processOrders(t *testing.T) {
	repo := repository.NewMockRepository()
	
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		accrual := 500.0
		json.NewEncoder(w).Encode(models.AccrualResponse{
			Order:   "12345678903",
			Status:  "PROCESSED",
			Accrual: accrual,
		})
	}))
	defer server.Close()

	accrualClient := accrual.NewClient(server.URL)
	w := NewWorker(repo, accrualClient)

	// Add an unprocessed order
	repo.Orders["12345678903"] = &models.Order{
		Number: "12345678903",
		Status: models.StatusNew,
		UserID: 1,
	}

	w.processOrders(context.Background())

	order, _ := repo.GetOrderByNumber(context.Background(), "12345678903")
	if order.Status != models.StatusProcessed {
		t.Errorf("Expected status PROCESSED, got %s", order.Status)
	}
	if order.Accrual == nil || *order.Accrual != 500.0 {
		t.Errorf("Expected accrual 500.0, got %v", order.Accrual)
	}
}

func TestWorker_Start(t *testing.T) {
	repo := repository.NewMockRepository()
	accrualClient := accrual.NewClient("http://localhost:1234")
	w := NewWorker(repo, accrualClient)

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	w.Start(ctx)
}
