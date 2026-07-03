package usecase

import (
	"MoneyFlow/internal/domain"
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// Mock Repository
type mockIncomeRepo struct {
	mock.Mock
}

func (m *mockIncomeRepo) Create(ctx context.Context, i *domain.Income) error {
	args := m.Called(ctx, i)
	return args.Error(0)
}

func (m *mockIncomeRepo) GetAll(ctx context.Context, userID int64) ([]domain.Income, error) {
	args := m.Called(ctx, userID)
	return args.Get(0).([]domain.Income), args.Error(1)
}

func (m *mockIncomeRepo) Delete(ctx context.Context, id string, userID int64) error {
	args := m.Called(ctx, id, userID)
	return args.Error(0)
}

func (m *mockIncomeRepo) Update(ctx context.Context, id string, i *domain.Income, userID int64) error {
	args := m.Called(ctx, id, i, userID)
	return args.Error(0)
}

// 1. Hatalı Tutar Testi
func TestCreateIncome_InvalidAmount(t *testing.T) {
	mockRepo := new(mockIncomeRepo)
	usecase := NewIncomeUsecase(mockRepo)
	income := &domain.Income{Amount: 0, Source: "Salary"}

	err := usecase.Create(context.Background(), income)

	assert.Error(t, err)
	assert.ErrorIs(t, err, domain.ErrInvalidInput)
	mockRepo.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
}

// 2. Başarılı Create Testi
func TestCreateIncome_Success(t *testing.T) {
	mockRepo := new(mockIncomeRepo)
	usecase := NewIncomeUsecase(mockRepo)
	income := &domain.Income{Amount: 1000.0, Source: "Freelance"}

	mockRepo.On("Create", mock.Anything, income).Return(nil)

	err := usecase.Create(context.Background(), income)

	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

// 3. Başarılı Listeleme Testi
func TestGetAllIncome_Success(t *testing.T) {
	mockRepo := new(mockIncomeRepo)
	usecase := NewIncomeUsecase(mockRepo)
	expectedList := []domain.Income{{ID: 1, Amount: 500.0, Source: "Bonus"}}

	mockRepo.On("GetAll", mock.Anything, int64(1)).Return(expectedList, nil)

	list, err := usecase.GetAll(context.Background(), 1)

	assert.NoError(t, err)
	assert.Equal(t, expectedList, list)
	mockRepo.AssertExpectations(t)
}

func TestDeleteIncome_Success(t *testing.T) {
	mockRepo := new(mockIncomeRepo)
	usecase := NewIncomeUsecase(mockRepo)

	// Mock: "Delete çağrıldığında hiçbir hata dönme"
	mockRepo.On("Delete", mock.Anything, "1", int64(1)).Return(nil)

	err := usecase.Delete(context.Background(), "1", 1)

	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestUpdateIncome_Success(t *testing.T) {
	mockRepo := new(mockIncomeRepo)
	usecase := NewIncomeUsecase(mockRepo)
	income := &domain.Income{Amount: 750.0, Source: "Bonus"}

	mockRepo.On("Update", mock.Anything, "1", income, int64(1)).Return(nil)

	err := usecase.Update(context.Background(), "1", income, 1)

	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

// 4. Hata Senaryosu: Repository hata dönerse
func TestCreateIncome_RepositoryError(t *testing.T) {
	mockRepo := new(mockIncomeRepo)
	usecase := NewIncomeUsecase(mockRepo)
	income := &domain.Income{Amount: 500.0, Source: "Salary"}

	// Senaryo: Repository bir veritabanı hatası dönüyor
	dbErr := errors.New("db connection lost")
	mockRepo.On("Create", mock.Anything, income).Return(dbErr)

	err := usecase.Create(context.Background(), income)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "db connection lost")
	mockRepo.AssertExpectations(t)
}

// 5. Context İptal Senaryosu
func TestCreateIncome_ContextCancelled(t *testing.T) {
	mockRepo := new(mockIncomeRepo)
	usecase := NewIncomeUsecase(mockRepo)
	income := &domain.Income{Amount: 500.0, Source: "Salary"}

	// Context'i hemen iptal et
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	mockRepo.On("Create", ctx, income).Return(context.Canceled)

	err := usecase.Create(ctx, income)

	assert.Error(t, err)
	assert.ErrorIs(t, err, context.Canceled)
	mockRepo.AssertExpectations(t)
}
