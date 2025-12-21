package models

import "gorm.io/gorm"

type User struct {
	gorm.Model
	UserName     string `gorm:"uniqueIndex;size:64;not null" json:"username"`
	PasswordHash string `gorm:"not null"`
}
