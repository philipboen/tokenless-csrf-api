package utils

import (
	"errors"
	"time"
)

var (
	QueryTimeoutDuration  = time.Second * 5
	ErrDuplicateEmail     = errors.New("email already in use")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrInvalidToken       = errors.New("invalid token")
	ErrTokenExpired       = errors.New("token expired")
	ErrEmailNotVerified   = errors.New("email not verified")
	ErrForbidden          = errors.New("forbidden request")
	ErrUnauthorized       = errors.New("unauthorized request")
	ErrSessionInvalid     = errors.New("session invalid")
	ErrSessionExpired     = errors.New("session expired")
	ErrTooManyRequests    = errors.New("too many requests")
	ErrDBNotReady         = errors.New("database not ready")
)

const (
	ErrCodeBadRequest          = "BAD_REQUEST"
	ErrCodeInternalServerError = "INTERNAL_SERVER_ERROR"
	ErrCodeUnauthorized        = "UNAUTHORIZED"
	ErrCodeMailGuard           = "MAIL_GUARD"
	ErrCodeUnprocessableEntity = "UNPROCESSABLE_ENTITY"
	ErrCodeDuplicateEmail      = "DUPLICATE_EMAIL"
	ErrCodeInvalidCredentials  = "INVALID_CREDENTIALS"
	ErrCodeInvalidToken        = "INVALID_TOKEN"
	ErrCodeEmailNotVerified    = "EMAIL_NOT_VERIFIED"
	ErrCodeForbidden           = "FORBIDDEN"
	ErrCodeSessionExpired      = "SESSION_EXPIRED"
	ErrCodeSessionInvalid      = "SESSION_INVALID"
	ErrCodeTooManyRequests     = "TOO_MANY_REQUESTS"
	ErrCodeServiceUnavailable  = "SERVICE_UNAVAILABLE"
)
