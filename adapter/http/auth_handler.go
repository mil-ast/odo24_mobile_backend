package httpapi

import (
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/mil-ast/odo24_mobile_backend/domain"
	"github.com/mil-ast/odo24_mobile_backend/security"
	"github.com/mil-ast/odo24_mobile_backend/usecase"
)

type AuthController struct {
	service *usecase.Auth
}

func NewAuthController(service *usecase.Auth) *AuthController {
	return &AuthController{service: service}
}

func (ctrl *AuthController) CheckAuth(c *gin.Context) {
	bearerToken := c.Request.Header.Get("Authorization")
	splitToken := strings.Split(bearerToken, " ")
	if len(splitToken) < 2 {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}

	userID, err := ctrl.service.Authenticate(splitToken[1])
	if err != nil {
		log.Printf("check token error: %v\n", err)
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}

	c.Set("userID", userID)
	c.Next()
}

func (ctrl *AuthController) Login(c *gin.Context) {
	var body struct {
		Email    string `json:"login" binding:"required,email"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		BindBadRequestWithAbort(c, "", err)
		return
	}

	if err := security.ValidatePasswordForLogin(body.Password); err != nil {
		BindBadRequestWithAbort(c, "Некорректный пароль", nil)
		return
	}

	token, err := ctrl.service.Login(body.Email, body.Password, c.ClientIP())
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrTooManyAttempts):
			BindErrorWithAbort(c, http.StatusTooManyRequests, "TooManyAttempts", "Слишком много попыток. Попробуйте позже", err)
		case errors.Is(err, domain.ErrUnauthorized):
			BindErrorWithAbort(c, http.StatusUnauthorized, "AuthError", "Неверный логин или пароль", nil)
		default:
			BindServiceErrorWithAbort(c, "LoginError", "Произошла ошибка при авторизации", err)
		}
		return
	}

	c.JSON(http.StatusOK, token)
}

func (ctrl *AuthController) RefreshToken(c *gin.Context) {
	bearerToken := c.Request.Header.Get("Authorization")
	splitToken := strings.Split(bearerToken, " ")
	if len(splitToken) < 2 {
		BindErrorWithAbort(c, http.StatusUnauthorized, "RefreshTokenError", "Некорректный токен авторизации", nil)
		return
	}

	var body struct {
		RefreshToken string `json:"refresh_token" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		BindBadRequestWithAbort(c, "", err)
		return
	}

	result, err := ctrl.service.Refresh(splitToken[1], body.RefreshToken)
	if err != nil {
		if errors.Is(err, domain.ErrUnauthorized) {
			BindErrorWithAbort(c, http.StatusUnauthorized, "RefreshError", "Ошибка обновления токена. Попробуйте переавторизоваться", err)
		} else {
			BindServiceErrorWithAbort(c, "RefreshTokenError", "Ошибка обновления токена", err)
		}
		return
	}

	c.JSON(http.StatusOK, result)
}

func (ctrl *AuthController) ChangePassword(c *gin.Context) {
	userID := c.MustGet("userID").(uint64)

	var body struct {
		CurrentPassword string `json:"current_password" binding:"required"`
		NewPassword     string `json:"new_password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		BindBadRequestWithAbort(c, "", err)
		return
	}

	if err := security.ValidatePasswordForLogin(body.CurrentPassword); err != nil {
		BindBadRequestWithAbort(c, "Некорректный пароль", nil)
		return
	}
	if err := security.ValidateNewPassword(body.NewPassword); err != nil {
		BindBadRequestWithAbort(c, security.PasswordLengthMessage(), nil)
		return
	}

	err := ctrl.service.ChangePassword(userID, body.CurrentPassword, body.NewPassword)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidPassword) {
			BindErrorWithAbort(c, http.StatusBadRequest, "InvalidPassword", "Неверный текущий пароль", nil)
			return
		}
		BindServiceErrorWithAbort(c, "ChangePasswordError", "Ошибка изменения пароля", err)
		return
	}

	BindNoContent(c)
}

func (ctrl *AuthController) Logout(c *gin.Context) {
	userID := c.MustGet("userID").(uint64)
	if err := ctrl.service.Logout(userID); err != nil {
		BindServiceErrorWithAbort(c, "LogoutError", "Не удалось завершить сессию", err)
		return
	}
	BindNoContent(c)
}
