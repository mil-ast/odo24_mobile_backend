package domain

import "errors"

var (
	ErrUnauthorized        = errors.New("unauthorize")
	ErrNoPermission        = errors.New("no_permission")
	ErrInvalidPassword     = errors.New("invalid password")
	ErrTooManyAttempts     = errors.New("too many attempts")
	ErrLoginAlreadyExists  = errors.New("errLoginAlreadyExists")
	ErrCodeAlreadySent     = errors.New("code has already been sent")
	ErrCodeDoesNotMatch    = errors.New("code does not match")
	ErrCodeTooManyAttempts = errors.New("code too many attempts")
	ErrSigningToken        = errors.New("error signing token")
	ErrNotFound            = errors.New("not found")
)
