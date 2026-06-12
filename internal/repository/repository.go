// Package repository handles data persistence for the Gophermart system.
package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"gophermart/internal/models"
	"iter"

	"github.com/pressly/goose/v3"
	_ "github.com/jackc/pgx/v5/stdlib"
)

var (
	// ErrUserAlreadyExists is returned when trying to register a login that is already taken.
	ErrUserAlreadyExists = errors.New("user already exists")
	// ErrOrderAlreadyExistsSameUser is returned when a user submits an order they've already submitted.
	ErrOrderAlreadyExistsSameUser = errors.New("order already exists for this user")
	// ErrOrderAlreadyExistsOtherUser is returned when a user submits an order already submitted by someone else.
	ErrOrderAlreadyExistsOtherUser = errors.New("order already exists for another user")
	// ErrInsufficientBalance is returned when a withdrawal request exceeds available funds.
	ErrInsufficientBalance = errors.New("insufficient balance")
)

// Repository defines the interface for data access operations.
type Repository interface {
	// CreateUser persists a new user and returns their ID.
	CreateUser(ctx context.Context, login, passwordHash string) (int, error)
	// GetUserByLogin retrieves a user by their login name.
	GetUserByLogin(ctx context.Context, login string) (*models.User, error)
	
	CreateOrder(ctx context.Context, number string, userID int) error
	// GetOrdersByUserID retrieves all orders for a specific user.
	GetOrdersByUserID(ctx context.Context, userID int) ([]models.Order, error)
	// GetOrderByNumber retrieves a single order by its number.
	GetOrderByNumber(ctx context.Context, number string) (*models.Order, error)
	// UpdateOrder updates the status and accrual of an existing order.
	UpdateOrder(ctx context.Context, order *models.Order) error
	// GetUnprocessedOrders returns an iterator over numbers of orders in NEW or PROCESSING states.
	GetUnprocessedOrders(ctx context.Context) iter.Seq2[string, error]

	// GetUserBalance calculates the current balance and total withdrawals for a user.
	GetUserBalance(ctx context.Context, userID int) (*models.Balance, error)
	// CreateWithdrawal records a points withdrawal for a user.
	CreateWithdrawal(ctx context.Context, userID int, orderNumber string, sum float64) error
	// GetWithdrawalsByUserID retrieves all withdrawal records for a specific user.
	GetWithdrawalsByUserID(ctx context.Context, userID int) ([]models.Withdrawal, error)
}

// PostgresRepository is a PostgreSQL implementation of the Repository interface using database/sql.
type PostgresRepository struct {
	db *sql.DB
}

// NewPostgresRepository initializes a new PostgresRepository with the given DSN.
func NewPostgresRepository(dsn string) (*PostgresRepository, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return &PostgresRepository{db: db}, nil
}

// RunMigrations applies database migrations from the specified directory.
func (r *PostgresRepository) RunMigrations(migrationsDir string) error {
	if err := goose.SetDialect("postgres"); err != nil {
		return err
	}
	if err := goose.Up(r.db, migrationsDir); err != nil {
		return err
	}
	return nil
}

func (r *PostgresRepository) Close() error {
	return r.db.Close()
}

func (r *PostgresRepository) CreateUser(ctx context.Context, login, passwordHash string) (int, error) {
	var id int
	err := r.db.QueryRowContext(ctx, "INSERT INTO users (login, password_hash) VALUES ($1, $2) RETURNING id", login, passwordHash).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, nil
}

func (r *PostgresRepository) GetUserByLogin(ctx context.Context, login string) (*models.User, error) {
	var user models.User
	err := r.db.QueryRowContext(ctx, "SELECT id, login, password_hash, created_at FROM users WHERE login = $1", login).
		Scan(&user.ID, &user.Login, &user.PasswordHash, &user.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

func (r *PostgresRepository) CreateOrder(ctx context.Context, number string, userID int) error {
	var existingUserID int
	err := r.db.QueryRowContext(ctx, "SELECT user_id FROM orders WHERE number = $1", number).Scan(&existingUserID)
	if err == nil {
		if existingUserID == userID {
			return ErrOrderAlreadyExistsSameUser
		}
		return ErrOrderAlreadyExistsOtherUser
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}

	_, err = r.db.ExecContext(ctx, "INSERT INTO orders (number, status, user_id) VALUES ($1, $2, $3)", number, models.StatusNew, userID)
	return err
}

func (r *PostgresRepository) GetOrdersByUserID(ctx context.Context, userID int) ([]models.Order, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT number, status, accrual, uploaded_at FROM orders WHERE user_id = $1 ORDER BY uploaded_at DESC", userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []models.Order
	for rows.Next() {
		var o models.Order
		if err := rows.Scan(&o.Number, &o.Status, &o.Accrual, &o.UploadedAt); err != nil {
			return nil, err
		}
		orders = append(orders, o)
	}
	return orders, rows.Err()
}

func (r *PostgresRepository) GetOrderByNumber(ctx context.Context, number string) (*models.Order, error) {
	var o models.Order
	err := r.db.QueryRowContext(ctx, "SELECT number, status, accrual, uploaded_at, user_id FROM orders WHERE number = $1", number).
		Scan(&o.Number, &o.Status, &o.Accrual, &o.UploadedAt, &o.UserID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &o, nil
}

func (r *PostgresRepository) UpdateOrder(ctx context.Context, order *models.Order) error {
	_, err := r.db.ExecContext(ctx, "UPDATE orders SET status = $1, accrual = $2 WHERE number = $3", order.Status, order.Accrual, order.Number)
	return err
}

//iter2 == возвращаем 2 значения - строку и ошибку
func (r *PostgresRepository) GetUnprocessedOrders(ctx context.Context) iter.Seq2[string, error] {
	//возвращаем итератор
	//теперь он возвращает по одному значению вместо []string
	//воркер ходит в него постоянно, поэтому теперь мы не загружаем все
	//а получаем по одной строке, обрабатываем ее и запрашиваем следующую

	return func(yield func(string, error) bool) {
		rows, err := r.db.QueryContext(ctx, "SELECT number FROM orders WHERE status IN ($1, $2)", models.StatusNew, models.StatusProcessing)
		if err != nil {
			yield("", err)
			return
		}
		defer rows.Close()

		for rows.Next() {
			var n string
			if err := rows.Scan(&n); err != nil {
				if !yield("", err) {
					return
				}
				continue
			}
			if !yield(n, nil) {
				return
			}
		}
		if err := rows.Err(); err != nil {
			yield("", err)
		}
	}
}

func (r *PostgresRepository) GetUserBalance(ctx context.Context, userID int) (*models.Balance, error) {
	var current, withdrawn float64
	
	err := r.db.QueryRowContext(ctx, "SELECT COALESCE(SUM(accrual), 0) FROM orders WHERE user_id = $1", userID).Scan(&current)
	if err != nil {
		return nil, err
	}

	err = r.db.QueryRowContext(ctx, "SELECT COALESCE(SUM(sum), 0) FROM withdrawals WHERE user_id = $1", userID).Scan(&withdrawn)
	if err != nil {
		return nil, err
	}

	return &models.Balance{
		Current:   current - withdrawn,
		Withdrawn: withdrawn,
	}, nil
}

func (r *PostgresRepository) CreateWithdrawal(ctx context.Context, userID int, orderNumber string, sum float64) error {
	//здесь у нас должна быть транзакция
	//многоступенчатая операция
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var current, withdrawn float64
	err = tx.QueryRowContext(ctx, "SELECT COALESCE(SUM(accrual), 0) FROM orders WHERE user_id = $1", userID).Scan(&current)
	if err != nil {
		return err
	}
	err = tx.QueryRowContext(ctx, "SELECT COALESCE(SUM(sum), 0) FROM withdrawals WHERE user_id = $1", userID).Scan(&withdrawn)
	if err != nil {
		return err
	}

	if current-withdrawn < sum {
		return ErrInsufficientBalance
	}

	_, err = tx.ExecContext(ctx, "INSERT INTO withdrawals (order_number, sum, user_id) VALUES ($1, $2, $3)", orderNumber, sum, userID)
	if err != nil {
		return err
	}

	return tx.Commit()
}

func (r *PostgresRepository) GetWithdrawalsByUserID(ctx context.Context, userID int) ([]models.Withdrawal, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT order_number, sum, processed_at FROM withdrawals WHERE user_id = $1 ORDER BY processed_at DESC", userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var withdrawals []models.Withdrawal
	for rows.Next() {
		var w models.Withdrawal
		if err := rows.Scan(&w.Order, &w.Sum, &w.ProcessedAt); err != nil {
			return nil, err
		}
		withdrawals = append(withdrawals, w)
	}
	return withdrawals, rows.Err()
}
