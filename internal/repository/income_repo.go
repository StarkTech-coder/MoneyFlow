package repository

import (
	"MoneyFlow/internal/database"
	"MoneyFlow/internal/domain"
	"context"
	"fmt"
)

type incomeRepo struct{}

func NewIncomeRepository() domain.IncomeRepository {
	return &incomeRepo{}
}

// 1. Create: Artık user_id ekliyoruz
func (r *incomeRepo) Create(ctx context.Context, i *domain.Income) error {
	_, err := database.DB.Exec(ctx,
		"INSERT INTO income (user_id, amount, source) VALUES ($1, $2, $3)",
		i.UserID, i.Amount, i.Source) // UserID eklendi!

	if err != nil {
		return fmt.Errorf("Income creation error: %w", err)
	}
	return nil
}

// 2. GetAll: Artık sadece o kullanıcının verilerini çekiyoruz
func (r *incomeRepo) GetAll(ctx context.Context, userID int64) ([]domain.Income, error) {
	// WHERE user_id = $1 eklendi!
	rows, err := database.DB.Query(ctx, "SELECT id, user_id, amount, source FROM income WHERE user_id = $1", userID)
	if err != nil {
		return nil, fmt.Errorf("Failed to retrieve incomes: %w", err)
	}
	defer rows.Close()

	var list []domain.Income
	for rows.Next() {
		var i domain.Income
		if err := rows.Scan(&i.ID, &i.UserID, &i.Amount, &i.Source); err != nil {
			return nil, fmt.Errorf("Failed to scan income data: %w", err)
		}
		list = append(list, i)
	}
	return list, nil
}

// 3. Delete ve Update: Güvenlik için user_id kontrolü şart!
func (r *incomeRepo) Delete(ctx context.Context, id string, userID int64) error {
	// Sadece o kullanıcının verisi ise sil
	result, err := database.DB.Exec(ctx, "DELETE FROM income WHERE id=$1 AND user_id=$2", id, userID)
	if err != nil {
		return fmt.Errorf("Income deletion error: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("Income not found: %w", domain.ErrNotFound)
	}

	return nil
}

func (r *incomeRepo) Update(ctx context.Context, id string, i *domain.Income, userID int64) error {
	// Veritabanı sorgusunda hem ID hem de UserID kontrolü yapıyoruz (Güvenlik!)
	res, err := database.DB.Exec(ctx,
		"UPDATE income SET amount=$1, source=$2 WHERE id=$3 AND user_id=$4",
		i.Amount, i.Source, id, userID)

	if err != nil {
		return fmt.Errorf("Income update error: %w", err)
	}

	if res.RowsAffected() == 0 {
		return fmt.Errorf("Income not found: %w", domain.ErrNotFound)
	}

	return nil
}
