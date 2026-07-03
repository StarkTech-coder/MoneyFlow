package usecase

import (
	"MoneyFlow/internal/domain"
	"context"
	"fmt"
)

type expenseUsecase struct {
	repo domain.ExpenseRepository
}

func NewExpenseUsecase(r domain.ExpenseRepository) domain.ExpenseUsecase {
	return &expenseUsecase{repo: r}
}

func (u *expenseUsecase) Create(ctx context.Context, e *domain.Expense) error {
	// Domain'deki özel hataları kullanıyoruz (400 Bad Request dönecek)
	if e.Amount <= 0 {
		return fmt.Errorf("%w: amount must be greater than 0", domain.ErrInvalidInput)
	}
	if e.Category == "" {
		return fmt.Errorf("%w: category cannot be empty", domain.ErrInvalidInput)
	}
	return u.repo.Create(ctx, e)
}

func (u *expenseUsecase) GetAll(ctx context.Context, userID int64) ([]domain.Expense, error) {
	return u.repo.GetAll(ctx, userID)
}

func (u *expenseUsecase) Delete(ctx context.Context, id string, userID int64) error {
	return u.repo.Delete(ctx, id, userID)
}

func (u *expenseUsecase) Update(ctx context.Context, id string, e *domain.Expense, userID int64) error {
	// Aynı şekilde burada da özel hata tiplerini kullanıyoruz
	if e.Amount <= 0 {
		return fmt.Errorf("%w: amount must be greater than 0", domain.ErrInvalidInput)
	}
	return u.repo.Update(ctx, id, e, userID)
}
