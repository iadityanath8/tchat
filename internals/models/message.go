package models

import "gorm.io/gorm"

type Message struct {
	gorm.Model

	UserID uint `gorm:"index;not null"`
	RoomID uint `gorm:"index;not null"`

	Body string `gorm:"type:text;not null"`
}
