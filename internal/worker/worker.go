package worker

import (
	"context"
	"gophermart/internal/accrual"
	"gophermart/internal/models"
	"gophermart/internal/repository"
	"log"
	"net/http"
	"time"

	"golang.org/x/sync/errgroup"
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

// Start запускает асинхронную обработку заказов.
// Использует errgroup для управления жизненным циклом и graceful shutdown.
func (w *Worker) Start(ctx context.Context) error {
	g, ctx := errgroup.WithContext(ctx)

	g.Go(func() error {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-ticker.C:
				w.processOrders(ctx)
			}
		}
	})

	return g.Wait()
}

func (w *Worker) processOrders(ctx context.Context) {
	for orderNumber, err := range w.repo.GetUnprocessedOrders(ctx) {
		if err != nil {
			log.Printf("worker: failed to get unprocessed order: %v", err)
			return
		}

		resp, status, err := w.accrualClient.GetAccrual(ctx, orderNumber)
		if err != nil {
			log.Printf("worker: failed to get accrual for order %s: %v", orderNumber, err)
			continue
		}

		if status == http.StatusTooManyRequests {
			log.Printf("worker: rate limited by accrual system")
			// ожидание прерывается при отмене контекста
			timer := time.NewTimer(10 * time.Second)
			select {
			case <-ctx.Done():
				timer.Stop()
				return
			case <-timer.C:
			}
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
