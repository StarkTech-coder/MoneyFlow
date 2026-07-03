package delivery

import (
	"MoneyFlow/internal/domain"
	"MoneyFlow/internal/repository"
	"MoneyFlow/internal/usecase"
	"net/http"

	"github.com/gin-gonic/gin"
)

var incomeUsecase = usecase.NewIncomeUsecase(repository.NewIncomeRepository())

func CreateIncome(c *gin.Context) {
	userID := getUserID(c)
	var req domain.Income
	if err := c.ShouldBindJSON(&req); err != nil {
		handleError(c, domain.ErrInvalidInput)
		return
	}
	req.UserID = userID // Modelin içine userID'yi yerleştiriyoruz

	err := incomeUsecase.Create(c.Request.Context(), &req)
	if err != nil {
		handleError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "income created successfully"})
}

func GetIncome(c *gin.Context) {
	userID := getUserID(c)
	list, err := incomeUsecase.GetAll(c.Request.Context(), userID) // userID gönderildi!
	if err != nil {
		handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, list)
}

func DeleteIncome(c *gin.Context) {
	userID := getUserID(c)
	id := c.Param("id")
	err := incomeUsecase.Delete(c.Request.Context(), id, userID) // userID gönderildi!
	if err != nil {
		handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "income deleted successfully"})
}

func PutIncome(c *gin.Context) {
	userID := getUserID(c)
	id := c.Param("id")
	var req domain.Income
	if err := c.ShouldBindJSON(&req); err != nil {
		handleError(c, domain.ErrInvalidInput)
		return
	}
	err := incomeUsecase.Update(c.Request.Context(), id, &req, userID) // userID gönderildi!
	if err != nil {
		handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "income updated successfully"})
}
