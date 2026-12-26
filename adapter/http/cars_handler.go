package httpapi

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/mil-ast/odo24_mobile_backend/domain"
	"github.com/mil-ast/odo24_mobile_backend/usecase"
)

type CarsController struct {
	service *usecase.Cars
}

func NewCarsController(srv *usecase.Cars) *CarsController {
	return &CarsController{service: srv}
}

func (ctrl *CarsController) GetCarsByCurrentUser(c *gin.Context) {
	userID := c.MustGet("userID").(uint64)
	cars, err := ctrl.service.List(userID)
	if err != nil {
		BindServiceErrorWithAbort(c, "GetCarsError", "Не удалось получить авто", err)
		return
	}
	if len(cars) == 0 {
		BindNoContent(c)
		return
	}
	c.JSON(http.StatusOK, cars)
}

func (ctrl *CarsController) GetCarsByCurrentUserV2(c *gin.Context) {
	userID := c.MustGet("userID").(uint64)
	cars, err := ctrl.service.ListV2(userID)
	if err != nil {
		BindServiceErrorWithAbort(c, "GetCarsV2Error", "Не удалось получить авто", err)
		return
	}
	if len(cars) == 0 {
		BindNoContent(c)
		return
	}
	c.JSON(http.StatusOK, cars)
}

func (ctrl *CarsController) Create(c *gin.Context) {
	userID := c.MustGet("userID").(uint64)

	var body struct {
		Name   string `json:"name" binding:"required"`
		Odo    uint32 `json:"odo"`
		Avatar bool   `json:"avatar"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		BindBadRequestWithAbort(c, "", err)
		return
	}

	car, err := ctrl.service.Create(userID, domain.CarCreate{Name: body.Name, Odo: body.Odo, Avatar: body.Avatar})
	if err != nil {
		BindServiceErrorWithAbort(c, "CarCreateError", "Не удалось создать авто", err)
		return
	}
	c.JSON(http.StatusOK, car)
}

func (ctrl *CarsController) Update(c *gin.Context) {
	carID := c.MustGet("carID").(uint64)

	var body struct {
		Name   string `json:"name" binding:"required"`
		Odo    uint32 `json:"odo"`
		Avatar bool   `json:"avatar"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		BindBadRequestWithAbort(c, "", err)
		return
	}

	err := ctrl.service.Update(domain.Car{CarID: carID, Name: body.Name, Odo: body.Odo, Avatar: body.Avatar})
	if err != nil {
		BindServiceErrorWithAbort(c, "CarUpdateError", "Не удалось изменить авто", err)
		return
	}
	BindNoContent(c)
}

func (ctrl *CarsController) UpdateODO(c *gin.Context) {
	carID := c.MustGet("carID").(uint64)

	var body struct {
		Odo uint32 `json:"odo"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		BindBadRequestWithAbort(c, "", err)
		return
	}

	if err := ctrl.service.UpdateODO(carID, body.Odo); err != nil {
		BindServiceErrorWithAbort(c, "CarUpdateODOError", "Не удалось сохранить пробег авто", err)
		return
	}
	BindNoContent(c)
}

func (ctrl *CarsController) Delete(c *gin.Context) {
	carID := c.MustGet("carID").(uint64)
	if err := ctrl.service.Delete(carID); err != nil {
		BindServiceErrorWithAbort(c, "CarDeleteError", "Не удалось удалить авто", err)
		return
	}
	BindNoContent(c)
}

func (ctrl *CarsController) SetPublic(c *gin.Context) {
	carID := c.MustGet("carID").(uint64)

	var body struct {
		Enabled *bool `json:"enabled" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		BindBadRequestWithAbort(c, "", err)
		return
	}

	state, err := ctrl.service.SetPublic(carID, *body.Enabled)
	if err != nil {
		BindServiceErrorWithAbort(c, "CarSetPublicError", "Не удалось изменить публичный доступ", err)
		return
	}
	c.JSON(http.StatusOK, state)
}

func (ctrl *CarsController) CheckParamCarID(c *gin.Context) {
	paramCarID, ok := c.Params.Get("carID")
	if !ok {
		BindBadRequestWithAbort(c, "Параметр carID обязателен", nil)
		return
	}

	carID, err := strconv.ParseUint(paramCarID, 10, 64)
	if err != nil {
		BindBadRequestWithAbort(c, "Ошибка парсинга carID", err)
		return
	}

	userID := c.MustGet("userID").(uint64)
	err = ctrl.service.CheckOwner(carID, userID)
	if err != nil {
		if errors.Is(err, domain.ErrNoPermission) {
			BindErrorWithAbort(c, http.StatusForbidden, "forbidden", "Нет доступа", err)
			return
		}
		BindServiceErrorWithAbort(c, "CarOwnerCheckError", "Не удалось проверить доступ", err)
		return
	}

	c.Set("carID", carID)
}
