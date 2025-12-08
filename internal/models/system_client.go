package models

import (
	"time"

	"google.golang.org/grpc/codes"
	"gorm.io/gorm"

	pkgerrors "gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/errors"
)

type SystemClient struct {
	gorm.Model
	Name             string `gorm:"type:varchar(255);not null"`
	ClientID         string `gorm:"type:varchar(255);uniqueIndex;not null"`
	ClientSecretHash string `gorm:"type:text;not null"`
	IsActive         bool   `gorm:"not null;default:true"`
	LastUsedAt       *time.Time
}

type ClientToken struct {
	ClientID  string
	ExpiresAt time.Time
	Raw       string
}

var (
	ErrSystemClientNotFound = pkgerrors.NewAuthError(codes.NotFound, "system client not found")
	ErrSystemClientInactive = pkgerrors.NewAuthError(codes.PermissionDenied, "system client is inactive")
	ErrInvalidClientSecret  = pkgerrors.NewAuthError(codes.Unauthenticated, "invalid client credentials")
	ErrMissingClientToken   = pkgerrors.NewAuthError(codes.Unauthenticated, "missing client token")
	ErrInvalidClientToken   = pkgerrors.NewAuthError(codes.Unauthenticated, "invalid client token")
)
