package errors

import (
	"fmt"
	"strings"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	ErrorTypeInternal       = "internal"
	ErrorTypeAuth           = "auth"
	ErrorTypeChangePassword = "change-password"
)

type APIError struct {
	Message string            `json:"message"`
	Type    string            `json:"type"`
	Data    map[string]string `json:"data,omitempty"`
	code    codes.Code
}

func NewAPIError(code codes.Code, errType, message string, data map[string]string) *APIError {
	if errType == "" {
		errType = determineType(message, code)
	}

	return &APIError{
		Message: message,
		Type:    errType,
		Data:    data,
		code:    code,
	}
}

func NewAuthError(code codes.Code, message string) *APIError {
	return NewAPIError(code, ErrorTypeAuth, message, nil)
}

func NewAuthErrorf(code codes.Code, format string, args ...interface{}) *APIError {
	return NewAuthError(code, fmt.Sprintf(format, args...))
}

func NewInternalError(message string) *APIError {
	return NewAPIError(codes.Internal, ErrorTypeInternal, message, nil)
}

func NewInternalErrorf(format string, args ...interface{}) *APIError {
	return NewInternalError(fmt.Sprintf(format, args...))
}

func NewChangePasswordError(code codes.Code, message string) *APIError {
	return NewAPIError(code, ErrorTypeChangePassword, message, map[string]string{
		"message": message,
		"type":    ErrorTypeChangePassword,
	})
}

func (e *APIError) Error() string {
	if e == nil {
		return ""
	}
	return e.Message
}

func (e *APIError) Code() codes.Code {
	if e == nil {
		return codes.Internal
	}
	return e.code
}

func (e *APIError) GRPCStatus() *status.Status {
	if e == nil {
		return status.New(codes.Internal, "internal error")
	}
	return status.New(e.code, e.Message)
}

func (e *APIError) GRPCError() error {
	return e.GRPCStatus().Err()
}

func defaultTypeByCode(code codes.Code) string {
	if code == codes.Internal {
		return ErrorTypeInternal
	}
	return ErrorTypeAuth
}

func determineType(message string, code codes.Code) string {
	lowered := strings.ToLower(message)

	switch {
	case strings.Contains(lowered, "активац"):
		return ErrorTypeChangePassword
	case strings.Contains(lowered, "пароль истёк"):
		return ErrorTypeChangePassword
	case strings.Contains(lowered, "смена пароля"):
		return ErrorTypeChangePassword
	case strings.Contains(lowered, "нельзя использовать последние пароли"):
		return ErrorTypeChangePassword
	}

	return defaultTypeByCode(code)
}

func APIErrorFromStatus(st *status.Status) *APIError {
	if st == nil {
		return NewInternalError("internal error")
	}

	return NewAPIError(st.Code(), determineType(st.Message(), st.Code()), st.Message(), nil)
}
