package domain

import "context"

type Report struct {
	TotalIncome  float64 `json:"total_income"`
	TotalExpense float64 `json:"total_expense"`
	Balance      float64 `json:"balance"`
}

type ReportRepository interface {
	GetTotalIncome(ctx context.Context, userID int64) (float64, error)
	GetTotalExpense(ctx context.Context, userID int64) (float64, error)
}

type ReportUsecase interface {
	GetReport(ctx context.Context, userID int64) (*Report, error)
}
