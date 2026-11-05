package service

import (
	"context"
	"errors"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"vigilant/internal/auth"
	"vigilant/internal/models"
	"vigilant/internal/repository"
)

const userPasswordHashCost = 12

var ErrInvalidCredentials = errors.New("invalid login or password")

type userService struct {
	repository repository.UserRepository
}

func NewUserService(repository repository.UserRepository) UserService {
	return &userService{repository: repository}
}

func (s *userService) CreateUser(ctx context.Context, user *models.User, password string) error {
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), userPasswordHashCost)
	if err != nil {
		return err
	}
	user.PasswordHash = string(passwordHash)
	return s.repository.CreateUser(ctx, user)
}

func (s *userService) AuthorizeUser(ctx context.Context, login, password string) (string, error) {
	user, err := s.repository.GetUserByLogin(ctx, login)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", ErrInvalidCredentials
	}
	if err != nil {
		return "", err
	}
	if user == nil || bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) != nil {
		return "", ErrInvalidCredentials
	}
	return auth.GenerateToken(user.ID)
}

func (s *userService) ListUsers(ctx context.Context) ([]models.User, error) {
	return s.repository.ListUsers(ctx)
}

func (s *userService) GetUser(ctx context.Context, id int) (*models.User, error) {
	return s.repository.GetUser(ctx, id)
}

func (s *userService) UpdateUser(ctx context.Context, id int, user *models.User, password string) error {
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), userPasswordHashCost)
	if err != nil {
		return err
	}
	user.PasswordHash = string(passwordHash)
	return s.repository.UpdateUser(ctx, id, user)
}

func (s *userService) DeleteUser(ctx context.Context, id int) error {
	return s.repository.DeleteUser(ctx, id)
}

var _ UserService = (*userService)(nil)
