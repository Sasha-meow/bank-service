package service

import (
	"bank-service/internal/constant"
	"bank-service/internal/logger"
	"bank-service/internal/model"
	"bank-service/internal/repository"
	"errors"
)

type UserService struct {
	userRepo *repository.UserRepository
}

func NewUserService(userRepo *repository.UserRepository) *UserService {
	return &UserService{userRepo: userRepo}
}

// getUserByID возвращает пользователя по id - внутренняя операция
func (userService *UserService) getUserByID(userID int64) (*model.User, error) {
	user, err := userService.userRepo.GetByID(userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New("user not found")
	}
	return user, nil
}

// GetUserEmail возвращает email пользователя по его id
func (userService *UserService) GetUserEmail(userID int64) (string, error) {
	user, err := userService.getUserByID(userID)
	if err != nil {
		return "", err
	}
	return user.Email, nil
}

// GetUserByID возвращает пользователя по id
func (userService *UserService) GetUserByID(userID int64) (*model.User, error) {
	user, err := userService.getUserByID(userID)
	if err != nil {
		return nil, logger.ErrorTechnical(err, logger.FailedToGetMsg(constant.User), nil)
	}
	return user, nil
}

// GetAllUsers возвращает всех юзеров НЕ админов
func (userService *UserService) GetAllUsers() ([]*model.User, error) {
	users, err := userService.userRepo.GetAll()
	if err != nil {
		return nil, logger.ErrorTechnical(err, logger.FailedToGetMsg(constant.User), nil)
	}

	return users, nil
}
