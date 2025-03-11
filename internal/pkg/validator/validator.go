package validator

import (
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"net/mail"
)

var (
	ErrValidationEmail = status.Error(codes.InvalidArgument, "неправильный формат email")
)

func ValidateEmail(email string) bool {
	_, err := mail.ParseAddress(email)
	return err == nil
}
