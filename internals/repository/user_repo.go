package repository

import (
	"errors"
	"tchat/internals/models"

	"gorm.io/gorm"
)

type UserRepository interface {
	Create(usr *models.User) error
	Delete(usr *models.User) error
	Update(usr *models.User) error
	GetUserByUserName(name string) (*models.User, error)
	GetUserByID(id uint) (*models.User, error)
}

type userRepository struct {
	db *gorm.DB
}

// GetUserByID implements UserRepository.
func (r *userRepository) GetUserByID(id uint) (*models.User, error) {
	var usr models.User
	err := r.db.Where("id = ?", id).First(&usr).Error
	return &usr, err
}

// Create implements UserRepository.
func (r *userRepository) Create(usr *models.User) error {
	return r.db.Create(usr).Error
}

// Delete implements UserRepository.
func (r *userRepository) Delete(usr *models.User) error {
	return r.db.Delete(usr).Error
}

// GetUserByUserName implements UserRepository.
func (r *userRepository) GetUserByUserName(name string) (*models.User, error) {
	var usr models.User
	err := r.db.Where("user_name = ?", name).First(&usr).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	return &usr, nil
}

// Update implements UserRepository.
func (r *userRepository) Update(usr *models.User) error {
	return r.db.Model(&models.User{}).
		Where("id = ?", usr.ID).
		Updates(map[string]interface{}{
			"username":      usr.UserName,
			"password_hash": usr.PasswordHash,
		}).Error
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db: db}
}
