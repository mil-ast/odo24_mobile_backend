package security

import (
	"errors"
	"fmt"
)

const (
	MinNewPasswordLen = 6
	MaxPasswordLen    = 256
)

var (
	ErrPasswordTooShort = errors.New("password too short")
	ErrPasswordTooLong  = errors.New("password too long")
)

// ValidatePasswordForLogin отсекает слишком длинный пароль до argon2.
// Минимальную длину здесь не проверяем: старые пароли короче нового порога должны входить.
func ValidatePasswordForLogin(password string) error {
	if len(password) > MaxPasswordLen {
		return ErrPasswordTooLong
	}
	return nil
}

func ValidateNewPassword(password string) error {
	if len(password) < MinNewPasswordLen {
		return ErrPasswordTooShort
	}
	return ValidatePasswordForLogin(password)
}

func PasswordLengthMessage() string {
	return fmt.Sprintf("Пароль должен быть от %d до %d символов", MinNewPasswordLen, MaxPasswordLen)
}
