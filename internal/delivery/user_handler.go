package delivery

import (
	"MoneyFlow/internal/domain"
	"MoneyFlow/internal/repository"
	"MoneyFlow/internal/usecase"
	"net/http"

	"github.com/gin-gonic/gin"
)

var userUsecase = usecase.NewUserUsecase(repository.NewUserRepository())

func Register(c *gin.Context) {
	var req domain.User
	if err := c.ShouldBindJSON(&req); err != nil {
		handleError(c, domain.ErrInvalidInput)
		return
	}
	
	err := userUsecase.Register(c.Request.Context(), &req)
	if err != nil {
		handleError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "user registered successfully"})
}

func Login(c *gin.Context) {
    type loginReq struct {
        Email    string `json:"email"`
        Password string `json:"password"`
    }
    var req loginReq
    if err := c.ShouldBindJSON(&req); err != nil {
        handleError(c, domain.ErrInvalidInput)
        return
    }

    token, err := userUsecase.Login(c.Request.Context(), req.Email, req.Password)
    if err != nil {
        handleError(c, err)
        return
    }
    c.JSON(http.StatusOK, gin.H{"token": token})
}