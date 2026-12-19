package httpapi

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/mil-ast/odo24_mobile_backend/domain"
	"github.com/mil-ast/odo24_mobile_backend/usecase"
)

type CarServicesController struct {
	service *usecase.CarServices
}

func NewCarServicesController(srv *usecase.CarServices) *CarServicesController {
	return &CarServicesController{service: srv}
}

func (ctrl *CarServicesController) GetServicesByCurrentUserAndGroup(c *gin.Context) {
	groupID := c.MustGet("groupID").(uint64)
	carID := c.MustGet("carID").(uint64)

	services, err := ctrl.service.List(carID, groupID)
	if err != nil {
		BindServiceErrorWithAbort(c, "GetServices", "Не удалось получить список записей", err)
		return
	}
	if len(services) == 0 {
		BindNoContent(c)
		return
	}
	c.JSON(http.StatusOK, services)
}

func (ctrl *CarServicesController) Create(c *gin.Context) {
	groupID := c.MustGet("groupID").(uint64)
	carID := c.MustGet("carID").(uint64)

	var body struct {
		Odo          *uint32 `json:"odo" binding:"omitempty"`
		NextDistance *uint32 `json:"next_distance" binding:"omitempty"`
		Dt           string  `json:"dt" binding:"required"`
		Description  *string `json:"description" binding:"omitempty"`
		Price        *uint32 `json:"price" binding:"omitempty"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		BindBadRequestWithAbort(c, "", nil)
		return
	}

	carService, err := ctrl.service.Create(domain.CarServiceCreate{
		CarID:        carID,
		GroupID:      groupID,
		Odo:          body.Odo,
		NextDistance: body.NextDistance,
		Dt:           body.Dt,
		Description:  body.Description,
		Price:        body.Price,
	})
	if err != nil {
		BindServiceErrorWithAbort(c, "ServiceCreateError", "Не удалось создать запись", err)
		return
	}
	c.JSON(http.StatusOK, carService)
}

func (ctrl *CarServicesController) Update(c *gin.Context) {
	serviceID := c.MustGet("serviceID").(uint64)

	var body struct {
		Odo          *uint32 `json:"odo" binding:"omitempty"`
		NextDistance *uint32 `json:"next_distance" binding:"omitempty"`
		Dt           string  `json:"dt" binding:"required"`
		Description  *string `json:"description" binding:"omitempty"`
		Price        *uint32 `json:"price" binding:"omitempty"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		BindBadRequestWithAbort(c, "", nil)
		return
	}

	err := ctrl.service.Update(domain.CarServiceUpdate{
		ServiceID:    serviceID,
		Odo:          body.Odo,
		NextDistance: body.NextDistance,
		Dt:           body.Dt,
		Description:  body.Description,
		Price:        body.Price,
	})
	if err != nil {
		BindServiceErrorWithAbort(c, "ServiceUpdateError", "Не удалось обновить запись", err)
		return
	}
	BindNoContent(c)
}

func (ctrl *CarServicesController) Delete(c *gin.Context) {
	serviceID := c.MustGet("serviceID").(uint64)
	if err := ctrl.service.Delete(serviceID); err != nil {
		BindServiceErrorWithAbort(c, "ServiceDeleteError", "Не удалось удалить запись", err)
		return
	}
	BindNoContent(c)
}

func (ctrl *CarServicesController) CheckParamServiceID(c *gin.Context) {
	userID := c.MustGet("userID").(uint64)
	paramServiceID, ok := c.Params.Get("serviceID")
	if !ok {
		BindBadRequestWithAbort(c, "Параметр serviceID обязателен", nil)
		return
	}

	serviceID, err := strconv.ParseUint(paramServiceID, 10, 64)
	if err != nil {
		BindBadRequestWithAbort(c, "Ошибка парсинга serviceID", err)
		return
	}

	err = ctrl.service.CheckOwner(userID, serviceID)
	if err != nil {
		if errors.Is(err, domain.ErrNoPermission) {
			BindErrorWithAbort(c, http.StatusForbidden, "forbidden", "Нет доступа", err)
			return
		}
		BindServiceErrorWithAbort(c, "ServiceOwnerCheckError", "Не удалось проверить доступ", err)
		return
	}

	c.Set("serviceID", serviceID)
}
