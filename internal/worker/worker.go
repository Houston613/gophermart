package worker

import (
	"context"
	"gophermart/internal/accrual"
	"gophermart/internal/models"
	"gophermart/internal/repository"
	"log"
	"net/http"
	"time"
)

type Worker struct {
	repo          repository.Repository
	accrualClient *accrual.Client
}

func NewWorker(repo repository.Repository, accrualClient *accrual.Client) *Worker {
	return &Worker{
		repo:          repo,
		accrualClient: accrualClient,
	}
}
//запускаем асинхронно
//причина такой обработки в том, что мы ходим во внешнюю систему, которая может быть недоступна или ограничивать количество запросов, поэтому мы не хотим блокировать основной поток обработки HTTP запросов
//также она может крайне долго отвечать, и мы не хотим держать HTTP соединение открытым в ожидании ответа от внешней системы
func (w *Worker) Start(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.processOrders(ctx)
		}
	}
}

func (w *Worker) processOrders(ctx context.Context) {
	orders, err := w.repo.GetUnprocessedOrders(ctx)
	if err != nil {
		log.Printf("worker: failed to get unprocessed orders: %v", err)
		return
	}

	for _, orderNumber := range orders {
		resp, status, err := w.accrualClient.GetAccrual(ctx, orderNumber)
		if err != nil {
			log.Printf("worker: failed to get accrual for order %s: %v", orderNumber, err)
			continue
		}

		if status == http.StatusTooManyRequests {
			log.Printf("worker: rate limited by accrual system")
			time.Sleep(10 * time.Second) // Simple backoff
			break
		}

		if status == http.StatusNoContent {
			continue
		}

		if status == http.StatusOK && resp != nil {
			w.updateOrder(ctx, orderNumber, resp)
		}
	}
}

func (w *Worker) updateOrder(ctx context.Context, orderNumber string, resp *models.AccrualResponse) {
	order, err := w.repo.GetOrderByNumber(ctx, orderNumber)
	if err != nil || order == nil {
		return
	}

	order.Status = models.OrderStatus(resp.Status)
	if resp.Accrual > 0 {
		order.Accrual = &resp.Accrual
	}

	if err := w.repo.UpdateOrder(ctx, order); err != nil {
		log.Printf("worker: failed to update order %s: %v", orderNumber, err)
	}
}
