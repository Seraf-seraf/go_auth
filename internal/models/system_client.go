package models

import (
	"time"

	"github.com/lib/pq"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type SystemClient struct {
	gorm.Model
	Name             string         `gorm:"type:varchar(255);not null"`
	ClientID         string         `gorm:"type:varchar(255);uniqueIndex;not null"`
	ClientSecretHash string         `gorm:"type:text;not null"`
	Scopes           pq.StringArray `gorm:"type:text[];not null"`
	IsActive         bool           `gorm:"not null;default:true"`
	LastUsedAt       *time.Time
}

type ClientToken struct {
	ClientID  string
	Scopes    []string
	ExpiresAt time.Time
	Raw       string
}

func (t *ClientToken) HasScope(scope string) bool {
	for _, s := range t.Scopes {
		if s == scope {
			return true
		}
	}
	return false
}

var (
	ErrSystemClientNotFound = status.Error(codes.NotFound, "system client not found")
	ErrSystemClientInactive = status.Error(codes.PermissionDenied, "system client is inactive")
	ErrInvalidClientSecret  = status.Error(codes.Unauthenticated, "invalid client credentials")
	ErrMissingClientScope   = status.Error(codes.PermissionDenied, "required client scope is missing")
	ErrMissingClientToken   = status.Error(codes.Unauthenticated, "missing client token")
	ErrInvalidClientToken   = status.Error(codes.Unauthenticated, "invalid client token")
)
