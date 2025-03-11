package models

import "time"

type ResetPasswordToken struct {
	ID        uint       `gorm:"primarykey"`
	UserID    uint       `gorm:"not null"`
	Token     string     `gorm:"type:varchar(255);unique;not null"`
	ExpiresAt time.Time  `gorm:"type:datetime;not null"`
	CreatedAt *time.Time `gorm:"type:datetime"`
	User      *User      `gorm:"foreignkey:UserID;references:ID;onUpdate:CASCADE;onDelete:CASCADE"`
}
