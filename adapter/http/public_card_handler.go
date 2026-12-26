package httpapi

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mil-ast/odo24_mobile_backend/domain"
	"github.com/mil-ast/odo24_mobile_backend/usecase"
)

type PublicCarCardController struct {
	service *usecase.PublicCarCard
}

func NewPublicCarCardController(service *usecase.PublicCarCard) *PublicCarCardController {
	return &PublicCarCardController{service: service}
}

func (ctrl *PublicCarCardController) Get(c *gin.Context) {
	card, err := ctrl.service.Get(c.Param("token"))
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			BindErrorWithAbort(c, http.StatusNotFound, "not_found", "Карточка не найдена", nil)
			return
		}
		BindServiceErrorWithAbort(c, "PublicCarCardError", "Не удалось получить карточку авто", err)
		return
	}
	c.JSON(http.StatusOK, card)
}
