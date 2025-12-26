package repository

import (
	"tchat/internals/models"

	"gorm.io/gorm"
)

type RoomRepository interface {
	Create(rms *models.Room) error
	Update(rms *models.Room) error
	Delete(rms *models.Room) error
	DeleteByID(id uint) error
	GetRoomName(name string) (*models.Room, error)
	GetByID(id uint) (*models.Room, error)
	FindPrivateRoom(username1, username2 string) (*models.Room, error)
}

type roomRepository struct {
	db *gorm.DB
}

func (r *roomRepository) FindPrivateRoom(username1, username2 string) (*models.Room, error) {
	var room models.Room

	name1 := username1 + "_" + username2
	err := r.db.Where("name = ? AND is_private = ?", name1, true).First(&room).Error

	if err == nil {
		return &room, nil
	}

	if err != gorm.ErrRecordNotFound {
		return nil, err
	}

	name2 := username2 + "_" + username1
	err = r.db.Where("name = ? AND is_private = ?", name2, true).First(&room).Error

	if err != nil {
		return nil, err
	}

	return &room, nil
}

// DeleteByID implements RoomRepository.
func (r *roomRepository) DeleteByID(id uint) error {
	return r.db.Delete(&models.Room{}, id).Error
}

// GetByID implements RoomRepository.
func (r *roomRepository) GetByID(id uint) (*models.Room, error) {
	var rms models.Room
	err := r.db.First(&rms, id).Error
	return &rms, err
}

// Delete implements RoomRepository.
func (r *roomRepository) Delete(rms *models.Room) error {
	return r.db.Delete(rms).Error
}

// GetRoomName implements RoomRepository.
func (r *roomRepository) GetRoomName(name string) (*models.Room, error) {
	var rms models.Room
	err := r.db.Where("name = ?", name).First(&rms).Error
	return &rms, err
}

// Update implements RoomRepository.
func (r *roomRepository) Update(rm *models.Room) error {
	res := r.db.Model(&models.Room{}).
		Where("id = ?", rm.ID).
		Updates(map[string]interface{}{
			"name":       rm.Name,
			"is_private": rm.IsPrivate,
		})

	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return res.Error
}

// create implements RoomRepository.
func (r *roomRepository) Create(rms *models.Room) error {
	return r.db.Create(rms).Error
}

func NewRoomRepository(db *gorm.DB) RoomRepository {
	return &roomRepository{db: db}
}
