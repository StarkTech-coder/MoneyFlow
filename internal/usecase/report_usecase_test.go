package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type mockReportRepo struct{ mock.Mock }

func (m *mockReportRepo) GetTotalIncome(ctx context.Context, u int64) (float64, error) {
	args := m.Called(ctx, u)
	return args.Get(0).(float64), args.Error(1)
}
func (m *mockReportRepo) GetTotalExpense(ctx context.Context, u int64) (float64, error) {
	args := m.Called(ctx, u)
	return args.Get(0).(float64), args.Error(1)
}

func TestGetReport_Success(t *testing.T) {
	mockRepo := new(mockReportRepo)
	usecase := NewReportUsecase(mockRepo)

	mockRepo.On("GetTotalIncome", mock.Anything, int64(1)).Return(1000.0, nil)
	mockRepo.On("GetTotalExpense", mock.Anything, int64(1)).Return(400.0, nil)

	report, err := usecase.GetReport(context.Background(), 1)

	assert.NoError(t, err)
	assert.Equal(t, 1000.0, report.TotalIncome)
	assert.Equal(t, 400.0, report.TotalExpense)
	assert.Equal(t, 600.0, report.Balance) // 1000 - 400
}

func TestGetReport_RepositoryError(t *testing.T) {
	mockRepo := new(mockReportRepo)
	usecase := NewReportUsecase(mockRepo)

	mockRepo.On("GetTotalIncome", mock.Anything, int64(1)).Return(0.0, errors.New("db error"))

	report, err := usecase.GetReport(context.Background(), 1)

	assert.Error(t, err)
	assert.Nil(t, report)
}
