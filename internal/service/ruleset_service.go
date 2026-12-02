package service

import (
	"context"
	"fmt"
	"time"

	"vigilant/internal/antifraud"
	"vigilant/internal/models"
	"vigilant/internal/repository"
)

type rulesetService struct {
	repository repository.RulesetRepository
}

func NewRulesetService(repository repository.RulesetRepository) RulesetService {
	return &rulesetService{repository: repository}
}

func (s *rulesetService) CreateRuleset(ctx context.Context, ruleset *models.Ruleset) error {
	if ruleset == nil {
		return fmt.Errorf("ruleset is required")
	}
	if _, err := antifraud.ConfigFromSnapshot(ruleset.ConfigSnapshot); err != nil {
		return err
	}
	now := time.Now().UTC()
	ruleset.ActivatedAt = &now
	ruleset.DeactivatedAt = nil
	return s.repository.CreateRuleset(ctx, ruleset)
}

func (s *rulesetService) ListRulesets(ctx context.Context) ([]models.Ruleset, error) {
	return s.repository.ListRulesets(ctx)
}

func (s *rulesetService) GetActiveRuleset(ctx context.Context) (*models.Ruleset, error) {
	return s.repository.GetActiveRuleset(ctx)
}

func (s *rulesetService) Evaluate(ctx context.Context, transaction antifraud.Transaction, data antifraud.Context) (int, antifraud.Decision, error) {
	ruleset, err := s.repository.GetActiveRuleset(ctx)
	if err != nil {
		return 0, antifraud.Decision{}, fmt.Errorf("load active ruleset: %w", err)
	}
	engine, err := antifraud.NewEngineFromSnapshot(ruleset.ConfigSnapshot)
	if err != nil {
		return 0, antifraud.Decision{}, fmt.Errorf("load ruleset version %d configuration: %w", ruleset.Version, err)
	}
	decision, err := engine.Evaluate(transaction, data)
	if err != nil {
		return ruleset.Version, antifraud.Decision{}, err
	}
	return ruleset.Version, decision, nil
}

var _ RulesetService = (*rulesetService)(nil)
