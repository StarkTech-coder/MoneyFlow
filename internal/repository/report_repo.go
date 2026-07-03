package repository

import (
	"MoneyFlow/internal/database"
	"context"
)

type reportRepo struct{}

func NewReportRepository() *reportRepo { return &reportRepo{} }

func (r *reportRepo) GetTotalIncome(ctx context.Context, userID int64) (float64, error) {
	var total float64
	err := database.DB.QueryRow(ctx, "SELECT COALESCE(SUM(amount), 0) FROM income WHERE user_id = $1", userID).Scan(&total)
	return total, err
}

func (r *reportRepo) GetTotalExpense(ctx context.Context, userID int64) (float64, error) {
	var total float64
	err := database.DB.QueryRow(ctx, "SELECT COALESCE(SUM(amount), 0) FROM expense WHERE user_id = $1", userID).Scan(&total)
	return total, err
}
