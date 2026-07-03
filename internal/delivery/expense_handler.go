package delivery

import (
	"MoneyFlow/internal/domain"
	"MoneyFlow/internal/repository"
	"MoneyFlow/internal/usecase"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Handler artık usecase ile konuşuyor.
var expenseUsecase = usecase.NewExpenseUsecase(repository.NewExpenseRepository())

func CreateExpense(c *gin.Context) {
	userID := getUserID(c)
	var req domain.Expense
	if err := c.ShouldBindJSON(&req); err != nil {
		handleError(c, domain.ErrInvalidInput)
		return
	}
	req.UserID = userID // Token'dan gelen güvenli ID

	err := expenseUsecase.Create(c.Request.Context(), &req)
	if err != nil {
		handleError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "Expense created successfully"})
}

func GetExpense(c *gin.Context) {
	userID := getUserID(c)
	list, err := expenseUsecase.GetAll(c.Request.Context(), userID)
	if err != nil {
		handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, list)
}

func DeleteExpense(c *gin.Context) {
	userID := getUserID(c)
	id := c.Param("id")
	err := expenseUsecase.Delete(c.Request.Context(), id, userID)
	if err != nil {
		handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Expense deleted successfully"})
}

func PutExpense(c *gin.Context) {
	userID := getUserID(c)
	id := c.Param("id")
	var req domain.Expense
	if err := c.ShouldBindJSON(&req); err != nil {
		handleError(c, domain.ErrInvalidInput)
		return
	}

	// Update sırasında da userID'yi iletiyoruz
	err := expenseUsecase.Update(c.Request.Context(), id, &req, userID)
	if err != nil {
		handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Expense updated successfully"})
}
