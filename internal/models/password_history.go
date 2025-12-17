package models

import "time"

type PasswordHistory struct {
	CreatedAt    time.Time `gorm:"not null"`
	ExpiresAt    time.Time `gorm:"not null"`
	PasswordHash string    `gorm:"type:text;not null"`
	ID           uint      `gorm:"primaryKey"`
	UserID       uint      `gorm:"not null;index"`
}

func (PasswordHistory) TableName() string {
	return "passwords_history"
}
