package service

import (
	"context"
	"uuid"

	"vigilant/internal/models"
	"vigilant/internal/repository"
)

type authorizationAttemptService struct {
	repository repository.AuthorizationAttemptRepository
}

func NewAuthorizationAttemptService(repository repository.AuthorizationAttemptRepository) AuthorizationAttemptService {
	return &authorizationAttemptService{repository: repository}
}

func (s *authorizationAttemptService) CreateAuthorizationAttempt(ctx context.Context, attempt *models.AuthorizationAttempt) error {
	if attempt.ID == "" {
		attempt.ID = uuid.NewV4().String()
	}
	return s.repository.CreateAuthorizationAttempt(ctx, attempt)
}

func (s *authorizationAttemptService) ListAuthorizationAttempts(ctx context.Context) ([]models.AuthorizationAttempt, error) {
	return s.repository.ListAuthorizationAttempts(ctx)
}

var _ AuthorizationAttemptService = (*authorizationAttemptService)(nil)
