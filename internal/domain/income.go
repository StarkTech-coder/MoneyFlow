package domain

import "context"

type Income struct {
	ID     int64   `json:"id"`
	UserID int64   `json:"user_id"`
	Amount float64 `json:"amount"`
	Source string  `json:"source"`
}

type IncomeRepository interface {
	Create(ctx context.Context, i *Income) error
	GetAll(ctx context.Context, userID int64) ([]Income, error)
	Delete(ctx context.Context, id string, userID int64) error
	Update(ctx context.Context, id string, i *Income, userID int64) error
}

type IncomeUsecase interface {
	Create(ctx context.Context, i *Income) error
	GetAll(ctx context.Context, userID int64) ([]Income, error)
	Delete(ctx context.Context, id string, userID int64) error
	Update(ctx context.Context, id string, i *Income, userID int64) error
}
