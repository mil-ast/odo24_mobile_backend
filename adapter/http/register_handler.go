package httpapi

import (
	"errors"
	"net/http"
	"net/mail"

	"github.com/gin-gonic/gin"
	"github.com/mil-ast/odo24_mobile_backend/domain"
	"github.com/mil-ast/odo24_mobile_backend/security"
	"github.com/mil-ast/odo24_mobile_backend/usecase"
)

type RegisterController struct {
	service *usecase.Register
}

func NewRegisterController(service *usecase.Register) *RegisterController {
	return &RegisterController{service: service}
}

func (ctrl *RegisterController) SendEmailCodeConfirmation(c *gin.Context) {
	var body struct {
		Email string `json:"email" binding:"required,email"`
	}
	if err := c.Bind(&body); err != nil {
		BindBadRequestWithAbort(c, "", err)
		return
	}

	emailAddr, err := mail.ParseAddress(body.Email)
	if err != nil {
		BindBadRequestWithAbort(c, "Некорректный Email", err)
		return
	}

	if err = ctrl.service.SendEmailCode(emailAddr.Address, c.ClientIP()); err != nil {
		if errors.Is(err, domain.ErrTooManyAttempts) {
			BindErrorWithAbort(c, http.StatusTooManyRequests, "TooManyAttempts", "Слишком много попыток. Попробуйте позже", err)
			return
		}
		BindServiceErrorWithAbort(c, "SendEmailCodeConfirmationError", "Не удалось отправить сообщение на почту", err)
		return
	}

	BindNoContent(c)
}

func (ctrl *RegisterController) RegisterByEmail(c *gin.Context) {
	var body struct {
		Email    string `json:"email" binding:"required,email"`
		Code     uint32 `json:"code" binding:"required"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		BindBadRequestWithAbort(c, "", err)
		return
	}

	emailAddr, err := mail.ParseAddress(body.Email)
	if err != nil {
		BindBadRequestWithAbort(c, "Некорректный Email", err)
		return
	}

	if err = security.ValidateNewPassword(body.Password); err != nil {
		BindBadRequestWithAbort(c, security.PasswordLengthMessage(), nil)
		return
	}

	err = ctrl.service.RegisterByEmail(emailAddr.Address, body.Code, body.Password, c.ClientIP())
	if err != nil {
		if errors.Is(err, domain.ErrTooManyAttempts) {
			BindErrorWithAbort(c, http.StatusTooManyRequests, "TooManyAttempts", "Слишком много попыток. Попробуйте позже", err)
			return
		}
		if errors.Is(err, domain.ErrCodeDoesNotMatch) || errors.Is(err, domain.ErrCodeTooManyAttempts) {
			BindErrorWithAbort(c, http.StatusForbidden, "ConfirmCodeError", "Неверный код подтверждения", err)
			return
		}
		if errors.Is(err, domain.ErrLoginAlreadyExists) {
			BindErrorWithAbort(c, http.StatusConflict, "LoginAlreadyExists", "Такой логин уже существует", err)
			return
		}
		BindServiceErrorWithAbort(c, "RegisterByEmailError", "Непредвиденная ошибка регистрации", err)
		return
	}

	BindNoContent(c)
}

func (ctrl *RegisterController) RecoverSendEmailCodeConfirmation(c *gin.Context) {
	var body struct {
		Email string `json:"email" binding:"required,email"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		BindBadRequestWithAbort(c, "", err)
		return
	}

	emailAddr, err := mail.ParseAddress(body.Email)
	if err != nil {
		BindBadRequestWithAbort(c, "Некорректный Email", err)
		return
	}

	err = ctrl.service.SendRecoveryCode(emailAddr.Address, c.ClientIP())
	if err != nil {
		if errors.Is(err, domain.ErrTooManyAttempts) {
			BindErrorWithAbort(c, http.StatusTooManyRequests, "TooManyAttempts", "Слишком много попыток. Попробуйте позже", err)
			return
		}
		if errors.Is(err, domain.ErrCodeAlreadySent) {
			BindErrorWithAbort(c, http.StatusTooManyRequests, "CodeHasAlreadyBeenSent", "Код подтверждения уже был отправлен", err)
		} else {
			BindServiceErrorWithAbort(c, "RecoverSendEmailCodeError", "Непредвиденная ошибка при отправке код подтверждения", err)
		}
		return
	}

	BindNoContent(c)
}

func (ctrl *RegisterController) RecoverPassword(c *gin.Context) {
	var body struct {
		Email    string `json:"email" binding:"required,email"`
		Code     uint32 `json:"code" binding:"required"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		BindBadRequestWithAbort(c, "", err)
		return
	}

	emailAddr, err := mail.ParseAddress(body.Email)
	if err != nil {
		BindBadRequestWithAbort(c, "Некорректный Email", err)
		return
	}

	if err = security.ValidateNewPassword(body.Password); err != nil {
		BindBadRequestWithAbort(c, security.PasswordLengthMessage(), nil)
		return
	}

	err = ctrl.service.RecoverPassword(emailAddr.Address, body.Code, body.Password, c.ClientIP())
	if err != nil {
		if errors.Is(err, domain.ErrTooManyAttempts) {
			BindErrorWithAbort(c, http.StatusTooManyRequests, "TooManyAttempts", "Слишком много попыток. Попробуйте позже", err)
			return
		}
		if errors.Is(err, domain.ErrCodeDoesNotMatch) || errors.Is(err, domain.ErrCodeTooManyAttempts) {
			BindErrorWithAbort(c, http.StatusForbidden, "ConfirmCodeError", "Неверный код подтверждения", err)
			return
		}
		BindServiceErrorWithAbort(c, "PasswordRecoveryError", "Непредвиденная ошибка восстановления пароля", err)
		return
	}

	BindNoContent(c)
}
