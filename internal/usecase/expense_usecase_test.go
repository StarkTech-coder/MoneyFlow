package usecase

import (
	"MoneyFlow/internal/domain"
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// 1. Mock Repository
type mockExpenseRepo struct {
	mock.Mock
}

func (m *mockExpenseRepo) Create(ctx context.Context, e *domain.Expense) error {
	args := m.Called(ctx, e)
	return args.Error(0)
}

func (m *mockExpenseRepo) GetAll(ctx context.Context, userID int64) ([]domain.Expense, error) {
	args := m.Called(ctx, userID)
	return args.Get(0).([]domain.Expense), args.Error(1)
}

func (m *mockExpenseRepo) Delete(ctx context.Context, id string, userID int64) error {
	args := m.Called(ctx, id, userID)
	return args.Error(0)
}

func (m *mockExpenseRepo) Update(ctx context.Context, id string, e *domain.Expense, userID int64) error {
	args := m.Called(ctx, id, e, userID)
	return args.Error(0)
}

func TestCreateExpense_InvalidAmount(t *testing.T) {
	// 1. Mock hazırla
	mockRepo := new(mockExpenseRepo)
	usecase := NewExpenseUsecase(mockRepo)

	// 2. Geçersiz senaryo oluştur (Amount 0)
	expense := &domain.Expense{Amount: 0, Category: "Food"}

	// 3. Testi çalıştır
	err := usecase.Create(context.Background(), expense)

	// 4. Sonucu doğrula
	assert.Error(t, err)
	assert.ErrorIs(t, err, domain.ErrInvalidInput)

	// Repository hiç çağrılmamalı (Mock kontrolü)
	mockRepo.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
}

func TestCreateExpense_Success(t *testing.T) {
	mockRepo := new(mockExpenseRepo)
	usecase := NewExpenseUsecase(mockRepo)
	expense := &domain.Expense{Amount: 50.0, Category: "Market"}

	// Mock: Create çağrılırsa nil dön
	mockRepo.On("Create", mock.Anything, expense).Return(nil)

	err := usecase.Create(context.Background(), expense)

	assert.NoError(t, err)
	mockRepo.AssertExpectations(t) // Repo çağrısını doğrula
}

func TestGetAllExpense_Success(t *testing.T) {
	mockRepo := new(mockExpenseRepo)
	usecase := NewExpenseUsecase(mockRepo)
	expectedList := []domain.Expense{{ID: 1, Amount: 20.0, Category: "Ulaşım"}}

	// Mock: GetAll çağrıldığında bu liste dönsün
	mockRepo.On("GetAll", mock.Anything, int64(1)).Return(expectedList, nil)

	list, err := usecase.GetAll(context.Background(), 1)

	assert.NoError(t, err)
	assert.Equal(t, expectedList, list)
	mockRepo.AssertExpectations(t)
}

func TestCreateExpense_EmptyCategory(t *testing.T) {
	mockRepo := new(mockExpenseRepo)
	usecase := NewExpenseUsecase(mockRepo)
	expense := &domain.Expense{Amount: 50.0, Category: ""} // Boş kategori

	err := usecase.Create(context.Background(), expense)

	assert.Error(t, err)
	assert.ErrorIs(t, err, domain.ErrInvalidInput)
	mockRepo.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
}

func TestDeleteExpense_Success(t *testing.T) {
	mockRepo := new(mockExpenseRepo)
	usecase := NewExpenseUsecase(mockRepo)

	// Delete çağrıldığında hata dönmesin
	mockRepo.On("Delete", mock.Anything, "1", int64(1)).Return(nil)

	err := usecase.Delete(context.Background(), "1", 1)

	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestUpdateExpense_Success(t *testing.T) {
	mockRepo := new(mockExpenseRepo)
	usecase := NewExpenseUsecase(mockRepo)
	expense := &domain.Expense{Amount: 100.0, Category: "Fatura"}

	mockRepo.On("Update", mock.Anything, "1", expense, int64(1)).Return(nil)

	err := usecase.Update(context.Background(), "1", expense, 1)

	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestCreateExpense_RepositoryError(t *testing.T) {
	mockRepo := new(mockExpenseRepo)
	usecase := NewExpenseUsecase(mockRepo)
	expense := &domain.Expense{Amount: 50.0, Category: "Market"}

	// Senaryo: Repository hata döner
	dbErr := errors.New("db connection lost")
	mockRepo.On("Create", mock.Anything, expense).Return(dbErr)

	// İşlemi çalıştır
	err := usecase.Create(context.Background(), expense)

	// Hata doğrulama
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "db connection lost")
	mockRepo.AssertExpectations(t)
}

func TestCreateExpense_ContextCancelled(t *testing.T) {
	mockRepo := new(mockExpenseRepo)
	usecase := NewExpenseUsecase(mockRepo)
	expense := &domain.Expense{Amount: 50.0, Category: "Market"}

	// Context iptal edilir
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	// Repo context canceled döner
	mockRepo.On("Create", ctx, expense).Return(context.Canceled)

	err := usecase.Create(ctx, expense)

	assert.Error(t, err)
	assert.ErrorIs(t, err, context.Canceled)
	mockRepo.AssertExpectations(t)
}
