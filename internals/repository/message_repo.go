package repository

import (
	"tchat/internals/models"

	"gorm.io/gorm"
)

type MessageRepository interface {
	Create(msg *models.Message) error
	GetByID(id uint) (*models.Message, error)
	GetMessagesByRoom(roomID uint, limit, offset int) ([]*models.Message, error)
}

type messageRepository struct {
	db *gorm.DB
}

func (r *messageRepository) Create(msg *models.Message) error {
	return r.db.Create(msg).Error
}
func (r *messageRepository) GetByID(id uint) (*models.Message, error) {
	var msg models.Message
	err := r.db.First(&msg, id).Error
	if err != nil {
		return nil, err
	}
	return &msg, nil
}

func (r *messageRepository) GetMessagesByRoom(roomID uint, limit, offset int) ([]*models.Message, error) {
	var messages []*models.Message
	err := r.db.
		Where("room_id = ?", roomID).
		Order("created_at ASC").
		Limit(limit).
		Offset(offset).
		Find(&messages).Error
	if err != nil {
		return nil, err
	}
	return messages, nil
}

func NewMessageRepository(db *gorm.DB) MessageRepository {
	return &messageRepository{db: db}
}
