package repository

import (
	"context"
	"gophermart/internal/models"
	"iter"
)

type MockRepository struct {
	Users       map[string]*models.User
	Orders      map[string]*models.Order
	Withdrawals []models.Withdrawal
	NextUserID  int
}

func NewMockRepository() *MockRepository {
	return &MockRepository{
		Users:      make(map[string]*models.User),
		Orders:     make(map[string]*models.Order),
		NextUserID: 1,
	}
}

func (m *MockRepository) CreateUser(ctx context.Context, login, passwordHash string) (int, error) {
	if _, ok := m.Users[login]; ok {
		return 0, ErrUserAlreadyExists
	}
	id := m.NextUserID
	m.NextUserID++
	m.Users[login] = &models.User{
		ID:           id,
		Login:        login,
		PasswordHash: passwordHash,
	}
	return id, nil
}

func (m *MockRepository) GetUserByLogin(ctx context.Context, login string) (*models.User, error) {
	return m.Users[login], nil
}

func (m *MockRepository) CreateOrder(ctx context.Context, number string, userID int) error {
	if o, ok := m.Orders[number]; ok {
		if o.UserID == userID {
			return ErrOrderAlreadyExistsSameUser
		}
		return ErrOrderAlreadyExistsOtherUser
	}
	m.Orders[number] = &models.Order{
		Number: number,
		UserID: userID,
		Status: models.StatusNew,
	}
	return nil
}

func (m *MockRepository) GetOrdersByUserID(ctx context.Context, userID int) ([]models.Order, error) {
	var res []models.Order
	for _, o := range m.Orders {
		if o.UserID == userID {
			res = append(res, *o)
		}
	}
	return res, nil
}

func (m *MockRepository) GetOrderByNumber(ctx context.Context, number string) (*models.Order, error) {
	return m.Orders[number], nil
}

func (m *MockRepository) UpdateOrder(ctx context.Context, order *models.Order) error {
	m.Orders[order.Number] = order
	return nil
}

func (m *MockRepository) GetUnprocessedOrders(ctx context.Context) iter.Seq2[string, error] {
	return func(yield func(string, error) bool) {
		for n, o := range m.Orders {
			if o.Status == models.StatusNew || o.Status == models.StatusProcessing {
				if !yield(n, nil) {
					return
				}
			}
		}
	}
}

func (m *MockRepository) GetUserBalance(ctx context.Context, userID int) (*models.Balance, error) {
	var current, withdrawn float64
	for _, o := range m.Orders {
		if o.UserID == userID && o.Accrual != nil {
			current += *o.Accrual
		}
	}
	for _, w := range m.Withdrawals {
		if w.UserID == userID {
			withdrawn += w.Sum
		}
	}
	return &models.Balance{
		Current:   current - withdrawn,
		Withdrawn: withdrawn,
	}, nil
}

func (m *MockRepository) CreateWithdrawal(ctx context.Context, userID int, orderNumber string, sum float64) error {
	balance, _ := m.GetUserBalance(ctx, userID)
	if balance.Current < sum {
		return ErrInsufficientBalance
	}
	m.Withdrawals = append(m.Withdrawals, models.Withdrawal{
		Order:  orderNumber,
		Sum:    sum,
		UserID: userID,
	})
	return nil
}

func (m *MockRepository) GetWithdrawalsByUserID(ctx context.Context, userID int) ([]models.Withdrawal, error) {
	var res []models.Withdrawal
	for _, w := range m.Withdrawals {
		if w.UserID == userID {
			res = append(res, w)
		}
	}
	return res, nil
}
