package usecase

import (
	"MoneyFlow/internal/domain"
	"context"
	"fmt"
)

type incomeUsecase struct {
	repo domain.IncomeRepository
}

func NewIncomeUsecase(r domain.IncomeRepository) domain.IncomeUsecase {
	return &incomeUsecase{repo: r}
}

func (u *incomeUsecase) Create(ctx context.Context, i *domain.Income) error {
	if i.Amount <= 0 {
		return fmt.Errorf("%w: income amount must be greater than 0", domain.ErrInvalidInput)
	}
	return u.repo.Create(ctx, i)
}

func (u *incomeUsecase) GetAll(ctx context.Context, userID int64) ([]domain.Income, error) {
	return u.repo.GetAll(ctx, userID)
}

func (u *incomeUsecase) Delete(ctx context.Context, id string, userID int64) error {
	return u.repo.Delete(ctx, id, userID)
}

func (u *incomeUsecase) Update(ctx context.Context, id string, i *domain.Income, userID int64) error {
	if i.Amount <= 0 {
		return fmt.Errorf("%w: income amount must be greater than 0", domain.ErrInvalidInput)
	}
	return u.repo.Update(ctx, id, i, userID)
}
