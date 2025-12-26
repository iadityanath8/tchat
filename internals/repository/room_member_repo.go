package repository

import (
	"tchat/internals/models"

	"gorm.io/gorm"
)

type RoomMemberRepository interface {
	Add(userID, roomID uint) error
	AddMany(userIDs []uint, roomID uint) error
	Remove(userID, roomID uint) error

	Exists(userID, roomID uint) (bool, error)
	Members(roomID uint) ([]uint, error)
}

type roomMemberRepository struct {
	db *gorm.DB
}

func (r *roomMemberRepository) AddMany(userIDs []uint, roomID uint) error {
	if len(userIDs) == 0 {
		return nil
	}

	members := make([]models.RoomMember, 0, len(userIDs))
	for _, uid := range userIDs {
		members = append(members, models.RoomMember{
			UserID: uid,
			RoomID: roomID,
		})
	}
	return r.db.Create(&members).Error
}

func (r *roomMemberRepository) Add(userID, roomID uint) error {
	return r.db.Create(&models.RoomMember{
		UserID: userID,
		RoomID: roomID,
	}).Error
}

func (r *roomMemberRepository) Remove(userID, roomID uint) error {
	return r.db.
		Where("user_id = ? AND room_id = ?", userID, roomID).
		Delete(&models.RoomMember{}).Error
}

func (r *roomMemberRepository) Exists(userID, roomID uint) (bool, error) {
	var count int64
	err := r.db.
		Model(&models.RoomMember{}).
		Where("user_id = ? AND room_id = ?", userID, roomID).
		Count(&count).Error
	return count > 0, err
}

func (r *roomMemberRepository) Members(roomID uint) ([]uint, error) {
	var userIDs []uint
	err := r.db.
		Model(&models.RoomMember{}).
		Where("room_id = ?", roomID).
		Pluck("user_id", &userIDs).Error
	return userIDs, err
}

func NewRoomMemberRepository(db *gorm.DB) RoomMemberRepository {
	return &roomMemberRepository{db: db}
}
