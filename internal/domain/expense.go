package domain

import "context"

// Expense: Veri varlığımız (Entity)
type Expense struct {
	ID       int64   `json:"id"`
	UserID   int64   `json:"user_id"`
	Amount   float64 `json:"amount"`
	Category string  `json:"category"`
}

type ExpenseRepository interface {
	Create(ctx context.Context, e *Expense) error
	GetAll(ctx context.Context, userID int64) ([]Expense, error)
	Delete(ctx context.Context, id string, userID int64) error
	Update(ctx context.Context, id string, e *Expense, userID int64) error
}

type ExpenseUsecase interface {
	Create(ctx context.Context, e *Expense) error
	GetAll(ctx context.Context, userID int64) ([]Expense, error)
	Delete(ctx context.Context, id string, userID int64) error
	Update(ctx context.Context, id string, e *Expense, userID int64) error
}
