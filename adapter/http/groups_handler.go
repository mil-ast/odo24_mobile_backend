package httpapi

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/mil-ast/odo24_mobile_backend/domain"
	"github.com/mil-ast/odo24_mobile_backend/usecase"
)

type GroupsController struct {
	service *usecase.Groups
}

func NewGroupsController(srv *usecase.Groups) *GroupsController {
	return &GroupsController{service: srv}
}

func (ctrl *GroupsController) GetGroupsByCurrentUser(c *gin.Context) {
	userID := c.MustGet("userID").(uint64)
	groups, err := ctrl.service.ListByUser(userID)
	if err != nil {
		BindServiceErrorWithAbort(c, "GetGroupsError", "Не удалось получить группы", err)
		return
	}
	if len(groups) == 0 {
		BindNoContent(c)
		return
	}
	c.JSON(http.StatusOK, groups)
}

func (ctrl *GroupsController) GetGroupsByCar(c *gin.Context) {
	userID := c.MustGet("userID").(uint64)
	carID := c.MustGet("carID").(uint64)

	groups, err := ctrl.service.ListByCar(userID, carID)
	if err != nil {
		BindServiceErrorWithAbort(c, "GetGroupsByCarError", "Не удалось получить группы", err)
		return
	}
	if len(groups) == 0 {
		BindNoContent(c)
		return
	}
	c.JSON(http.StatusOK, groups)
}

func (ctrl *GroupsController) Create(c *gin.Context) {
	userID := c.MustGet("userID").(uint64)

	var body struct {
		Name string `json:"name" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		BindBadRequestWithAbort(c, "", err)
		return
	}

	group, err := ctrl.service.Create(userID, body.Name)
	if err != nil {
		BindServiceErrorWithAbort(c, "GroupsCreateError", "Не удалось создать группу", err)
		return
	}
	c.JSON(http.StatusOK, group)
}

func (ctrl *GroupsController) Update(c *gin.Context) {
	groupID := c.MustGet("groupID").(uint64)

	var body struct {
		Name string `json:"name" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		BindBadRequestWithAbort(c, "", err)
		return
	}

	if err := ctrl.service.Update(domain.Group{GroupID: groupID, Name: body.Name}); err != nil {
		BindServiceErrorWithAbort(c, "GroupsUpdateError", "Не удалось изменить группу", err)
		return
	}
	BindNoContent(c)
}

func (ctrl *GroupsController) UpdateSort(c *gin.Context) {
	userID := c.MustGet("userID").(uint64)

	var body []int64
	if err := c.ShouldBindJSON(&body); err != nil {
		BindBadRequestWithAbort(c, "", err)
		return
	}

	if err := ctrl.service.UpdateSort(userID, body); err != nil {
		BindServiceErrorWithAbort(c, "GroupsUpdateSortError", "Не удалось сохранить группировку групп", err)
		return
	}
	BindNoContent(c)
}

func (ctrl *GroupsController) Delete(c *gin.Context) {
	groupID := c.MustGet("groupID").(uint64)
	if err := ctrl.service.Delete(groupID); err != nil {
		BindServiceErrorWithAbort(c, "GroupsDeleteError", "Не удалось удалить группу", err)
		return
	}
	BindNoContent(c)
}

func (ctrl *GroupsController) CheckParamGroupID(c *gin.Context) {
	paramGroupID, ok := c.Params.Get("groupID")
	if !ok {
		BindBadRequestWithAbort(c, "Параметр groupID обязателен", nil)
		return
	}

	groupID, err := strconv.ParseUint(paramGroupID, 10, 64)
	if err != nil {
		BindBadRequestWithAbort(c, "Ошибка парсинга группы", err)
		return
	}

	userID := c.MustGet("userID").(uint64)
	err = ctrl.service.CheckOwner(groupID, userID)
	if err != nil {
		if errors.Is(err, domain.ErrNoPermission) {
			BindErrorWithAbort(c, http.StatusForbidden, "forbidden", "Нет доступа", err)
			return
		}
		BindServiceErrorWithAbort(c, "GroupOwnerCheckError", "Не удалось проверить доступ", err)
		return
	}

	c.Set("groupID", groupID)
}
