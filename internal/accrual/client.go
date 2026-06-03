// Package accrual provides a client for the external loyalty points calculation system.
package accrual

import (
	"context"
	"encoding/json"
	"fmt"
	"gophermart/internal/models"
	"net/http"
	"time"
)

//Клиент для работы с "черным ящиком"
//просто обертка над http клиентом, которая умеет делать запросы к accrual и обрабатывать ответы
type Client struct {
	baseURL string
	client  *http.Client
}

func NewClient(baseURL string) *Client {
	return &Client{
		baseURL: baseURL,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (c *Client) GetAccrual(ctx context.Context, orderNumber string) (*models.AccrualResponse, int, error) {
	url := fmt.Sprintf("%s/api/orders/%s", c.baseURL, orderNumber)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, 0, err
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusTooManyRequests {
		return nil, http.StatusTooManyRequests, nil
	}

	if resp.StatusCode == http.StatusNoContent {
		return nil, http.StatusNoContent, nil
	}

	if resp.StatusCode != http.StatusOK {
		return nil, resp.StatusCode, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var accrual models.AccrualResponse
	if err := json.NewDecoder(resp.Body).Decode(&accrual); err != nil {
		return nil, resp.StatusCode, err
	}

	return &accrual, http.StatusOK, nil
}
