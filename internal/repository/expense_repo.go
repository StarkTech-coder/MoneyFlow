package repository

import (
	"MoneyFlow/internal/database"
	"MoneyFlow/internal/domain"
	"context"
	"fmt"
)

type expenseRepo struct{}

func NewExpenseRepository() domain.ExpenseRepository {
	return &expenseRepo{}
}

// Create: Artık user_id kaydediyoruz
func (r *expenseRepo) Create(ctx context.Context, e *domain.Expense) error {
	_, err := database.DB.Exec(ctx,
		"INSERT INTO expense (user_id, amount, category) VALUES ($1, $2, $3)",
		e.UserID, e.Amount, e.Category)

	if err != nil {
		return fmt.Errorf("Expense creation error: %w", err)
	}
	return nil
}

// GetAll: Sadece giriş yapan kullanıcının giderlerini getiriyoruz
func (r *expenseRepo) GetAll(ctx context.Context, userID int64) ([]domain.Expense, error) {
	rows, err := database.DB.Query(ctx,
		"SELECT id, user_id, amount, category FROM expense WHERE user_id = $1",
		userID)
	if err != nil {
		return nil, fmt.Errorf("Failed to retrieve expenses: %w", err)
	}
	defer rows.Close()

	var list []domain.Expense
	for rows.Next() {
		var e domain.Expense
		if err := rows.Scan(&e.ID, &e.UserID, &e.Amount, &e.Category); err != nil {
			return nil, fmt.Errorf("Failed to scan expense data: %w", err)
		}
		list = append(list, e)
	}
	return list, nil
}

// Delete: Sadece o kullanıcının giderini sil
func (r *expenseRepo) Delete(ctx context.Context, id string, userID int64) error {
	result, err := database.DB.Exec(ctx, "DELETE FROM expense WHERE id=$1 AND user_id=$2", id, userID)
	if err != nil {
		return fmt.Errorf("Expense deletion error: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("Expense not found: %w", domain.ErrNotFound)
	}
	return nil
}

// Update: Sadece o kullanıcının giderini güncelle
func (r *expenseRepo) Update(ctx context.Context, id string, e *domain.Expense, userID int64) error {
	res, err := database.DB.Exec(ctx,
		"UPDATE expense SET amount=$1, category=$2 WHERE id=$3 AND user_id=$4",
		e.Amount, e.Category, id, userID)

	if err != nil {
		return fmt.Errorf("Expense update error: %w", err)
	}

	if res.RowsAffected() == 0 {
		return fmt.Errorf("Expense not found: %w", domain.ErrNotFound)
	}
	return nil
}
