package services

import (
	"errors"
	"interviewLiveCode/internal/infra/models"
	"interviewLiveCode/internal/infra/repository"
)

type UserManagementService interface {
	GetUserByID(userID int) (*models.User, error)
}

type UserManagementServiceImpl struct {
	userRepo repository.UserRepositoy
}

func NewUserManagementService(userRepo repository.UserRepositoy) *UserManagementServiceImpl {
	return &UserManagementServiceImpl{
		userRepo: userRepo,
	}
}

func (um *UserManagementServiceImpl) GetUserByID(userID int) (*models.User, error) {
	if userID == 0 {
		return nil, errors.New("user id is required")
	}

	return um.userRepo.GetUserByID(userID)
}
