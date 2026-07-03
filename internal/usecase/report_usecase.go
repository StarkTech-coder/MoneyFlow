package usecase

import (
	"MoneyFlow/internal/domain"
	"context"
	"fmt"
)

type reportUsecase struct {
	repo domain.ReportRepository
}

func NewReportUsecase(r domain.ReportRepository) domain.ReportUsecase {
	return &reportUsecase{repo: r}
}

// GetReport: Artık userID alıyor ve hataları kontrol ediyor
func (u *reportUsecase) GetReport(ctx context.Context, userID int64) (*domain.Report, error) {
	// Gelirleri çek
	inc, err := u.repo.GetTotalIncome(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("income report error: %w", err)
	}

	// Giderleri çek
	exp, err := u.repo.GetTotalExpense(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("expense report error: %w", err)
	}

	// Hesaplamayı yap ve dön
	return &domain.Report{
		TotalIncome:  inc,
		TotalExpense: exp,
		Balance:      inc - exp,
	}, nil
}
