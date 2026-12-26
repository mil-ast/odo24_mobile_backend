package httpapi

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mil-ast/odo24_mobile_backend/usecase"
)

type Controllers struct {
	Auth          *usecase.Auth
	Register      *usecase.Register
	Cars          *usecase.Cars
	Groups        *usecase.Groups
	CarServices   *usecase.CarServices
	ServiceBook   *usecase.ServiceBook
	PublicCarCard *usecase.PublicCarCard
	AppVersion    *usecase.AppVersion
}

func NewRouter(ctrl Controllers) *gin.Engine {
	r := gin.New()
	_ = r.SetTrustedProxies([]string{"127.0.0.1", "::1"})
	r.Use(limitBody(1<<20), gin.Logger(), gin.CustomRecovery(func(c *gin.Context, recovered any) {
		log.Printf("panic: %v", recovered)
		c.AbortWithStatus(http.StatusInternalServerError)
	}))

	r.GET("/api/ping", Ping)

	appVersionCtrl := NewAppVersionController(ctrl.AppVersion)
	r.GET("/api/app_version", appVersionCtrl.Get)

	registerCtrl := NewRegisterController(ctrl.Register)
	apiRegister := r.Group("/api/register")
	apiRegister.POST("/register_send_code", registerCtrl.SendEmailCodeConfirmation)
	apiRegister.POST("/register_by_email", registerCtrl.RegisterByEmail)
	apiRegister.POST("/recover_send_code", registerCtrl.RecoverSendEmailCodeConfirmation)
	apiRegister.POST("/recover_password", registerCtrl.RecoverPassword)

	authCtrl := NewAuthController(ctrl.Auth)
	apiAuth := r.Group("/api/auth")
	apiAuth.POST("/login", authCtrl.Login)
	apiAuth.POST("/refresh_token", authCtrl.RefreshToken)
	apiAuth.POST("/change_password", authCtrl.CheckAuth, authCtrl.ChangePassword)
	apiAuth.POST("/logout", authCtrl.CheckAuth, authCtrl.Logout)

	carsCtrl := NewCarsController(ctrl.Cars)
	apiCars := r.Group("/api/cars", authCtrl.CheckAuth)
	apiCars.GET("", carsCtrl.GetCarsByCurrentUser)
	apiCars.POST("", carsCtrl.Create)

	apiCarsV2 := r.Group("/api/cars_v2", authCtrl.CheckAuth)
	apiCarsV2.GET("", carsCtrl.GetCarsByCurrentUserV2)

	apiCarsID := apiCars.Group("/:carID", carsCtrl.CheckParamCarID)
	apiCarsID.PUT("", carsCtrl.Update)
	apiCarsID.PUT("/update_odo", carsCtrl.UpdateODO)
	apiCarsID.PUT("/public", carsCtrl.SetPublic)
	apiCarsID.DELETE("", carsCtrl.Delete)

	pdfCtrl := NewPdfController(ctrl.ServiceBook)
	r.GET("/api/:carID/get_pdf", authCtrl.CheckAuth, carsCtrl.CheckParamCarID, pdfCtrl.GetServiceBookPDF)

	publicCardCtrl := NewPublicCarCardController(ctrl.PublicCarCard)
	r.GET("/api/public/cars/:token", publicCardCtrl.Get)

	groupsCtrl := NewGroupsController(ctrl.Groups)
	apiGroups := r.Group("/api/groups", authCtrl.CheckAuth)
	apiGroups.GET("", groupsCtrl.GetGroupsByCurrentUser)
	apiCarsID.GET("/groups", groupsCtrl.GetGroupsByCar)
	apiGroups.POST("", groupsCtrl.Create)
	apiGroups.POST("/update_sort", groupsCtrl.UpdateSort)
	apiGroupsID := apiGroups.Group("/:groupID", groupsCtrl.CheckParamGroupID)
	apiGroupsID.PUT("", groupsCtrl.Update)
	apiGroupsID.DELETE("", groupsCtrl.Delete)

	carServicesCtrl := NewCarServicesController(ctrl.CarServices)
	apiServiceCtrl := apiCarsID.Group("/groups/:groupID/services", groupsCtrl.CheckParamGroupID)
	apiServiceCtrl.GET("", carServicesCtrl.GetServicesByCurrentUserAndGroup)
	apiServiceCtrl.POST("", carServicesCtrl.Create)
	apiServiceCtrlID := r.Group("/api/services/:serviceID", authCtrl.CheckAuth, carServicesCtrl.CheckParamServiceID)
	apiServiceCtrlID.PUT("", carServicesCtrl.Update)
	apiServiceCtrlID.DELETE("", carServicesCtrl.Delete)

	return r
}

func limitBody(maxBytes int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes)
		c.Next()
	}
}
