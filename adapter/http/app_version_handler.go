package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mil-ast/odo24_mobile_backend/usecase"
)

type AppVersionController struct {
	service *usecase.AppVersion
}

func NewAppVersionController(srv *usecase.AppVersion) *AppVersionController {
	return &AppVersionController{service: srv}
}

func (ctrl *AppVersionController) Get(c *gin.Context) {
	version, err := ctrl.service.Current()
	if err != nil {
		BindServiceErrorWithAbort(c, "GetAppVersionError", "Не удалось получить версию приложения", err)
		return
	}

	c.JSON(http.StatusOK, version)
}
