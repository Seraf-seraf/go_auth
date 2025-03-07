package models

import (
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Email    string `gorm:"type:varchar(255);unique;not null"`
	Password string `gorm:"type:text;not null"`
}
