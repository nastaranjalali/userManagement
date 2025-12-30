package repository

import (
	"interviewLiveCode/internal/infra/models"

	"gorm.io/gorm"
)

type UserRepositoy interface {
	CreateUser(user *models.User) error
	GetUserByID(userID int) (*models.User, error)
}

type UserRepositoryImpl struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepositoy {
	return &UserRepositoryImpl{db: db}
}

func (r *UserRepositoryImpl) CreateUser(user *models.User) error {
	return r.db.Create(user).Error
}

func (r *UserRepositoryImpl) GetUserByID(userID int) (*models.User, error) {
	var user models.User

	err := r.db.
		Preload("Addresses").
		First(&user, "user_id = ?", userID).Error

	if err != nil {
		return nil, err
	}

	return &user, nil
}
