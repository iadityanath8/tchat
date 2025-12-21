package models

import (
	"time"

	"gorm.io/gorm"
)

type Room struct {
	gorm.Model
	Name      string `gorm:"uniqueIndex;size:128;not null" json:"name"`
	IsPrivate bool   `gorm:"index"`
}

type RoomMember struct {
	UserID uint `gorm:"primaryKey"`
	RoomID uint `gorm:"primaryKey"`

	CreatedAt time.Time
}
