package delivery

import (
	"MoneyFlow/internal/repository"
	"MoneyFlow/internal/usecase"
	"net/http"

	"github.com/gin-gonic/gin"
)

var reportUsecase = usecase.NewReportUsecase(repository.NewReportRepository())

func GetReport(c *gin.Context) {
	userID := getUserID(c)                                              // Token'dan alıyoruz
	report, err := reportUsecase.GetReport(c.Request.Context(), userID) // userID'yi iletiyoruz
	if err != nil {
		handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, report)
}
