package types

import (
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	AccessToken        Type = "accessToken"
	RefreshToken       Type = "refreshToken"
	ResetPasswordToken Type = "resetPasswordToken"
)

type Type string

var ErrInvalidTokenType = status.Error(codes.Internal, "invalid token type")
