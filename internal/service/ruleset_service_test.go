package service

import (
	"context"
	"testing"
	"time"

	"vigilant/internal/antifraud"
	"vigilant/internal/models"
)

type inMemoryRulesets struct {
	active *models.Ruleset
}

func (r *inMemoryRulesets) CreateRuleset(_ context.Context, ruleset *models.Ruleset) error {
	r.active = ruleset
	return nil
}

func (r *inMemoryRulesets) ListRulesets(context.Context) ([]models.Ruleset, error) {
	if r.active == nil {
		return nil, nil
	}
	return []models.Ruleset{*r.active}, nil
}

func (r *inMemoryRulesets) GetActiveRuleset(context.Context) (*models.Ruleset, error) {
	return r.active, nil
}

func TestCreatedRulesetBecomesTheConfigurationUsedByEngine(t *testing.T) {
	config := antifraud.DefaultConfig()
	config.ReviewAmountMinor = 25_000
	config.ReviewScore = 250
	snapshot := antifraud.SnapshotFromConfig(config)
	configJSON := map[string]any{
		"amount_currency":              snapshot.AmountCurrency,
		"review_score":                 snapshot.ReviewScore,
		"block_score":                  snapshot.BlockScore,
		"review_amount_minor":          snapshot.ReviewAmountMinor,
		"block_amount_minor":           snapshot.BlockAmountMinor,
		"card_velocity_limit":          snapshot.CardVelocityLimit,
		"card_velocity_window_seconds": snapshot.CardVelocityWindowSecs,
		"minimum_amount_history":       snapshot.MinimumAmountHistory,
		"unusual_amount_multiplier":    snapshot.UnusualAmountMultiplier,
		"high_risk_merchant_score":     snapshot.HighRiskMerchantScore,
		"card_velocity_score":          snapshot.CardVelocityScore,
		"unusual_amount_score":         snapshot.UnusualAmountScore,
		"cross_border_score":           snapshot.CrossBorderScore,
	}
	repository := &inMemoryRulesets{}
	service := NewRulesetService(repository)
	ruleset := &models.Ruleset{Version: 2, ContentChecksum: "checksum", ConfigSnapshot: configJSON}
	if err := service.CreateRuleset(context.Background(), ruleset); err != nil {
		t.Fatalf("CreateRuleset() error = %v", err)
	}
	if ruleset.ActivatedAt == nil || ruleset.DeactivatedAt != nil {
		t.Fatalf("created ruleset activation = (%v, %v), want active", ruleset.ActivatedAt, ruleset.DeactivatedAt)
	}

	transaction := antifraud.Transaction{
		CustomerID: "customer", CardID: "card", OccurredAt: time.Now(), AmountMinor: 25_000, Currency: "RUB",
	}
	version, decision, err := service.Evaluate(context.Background(), transaction, antifraud.Context{})
	if err != nil {
		t.Fatalf("Evaluate() error = %v", err)
	}
	if version != 2 || decision.Score != 250 || decision.Verdict != antifraud.VerdictReview {
		t.Fatalf("Evaluate() = version %d, decision %+v; want version 2 and REVIEW score 250", version, decision)
	}
}

func TestCreateRulesetRejectsCustomRuleBlocks(t *testing.T) {
	repository := &inMemoryRulesets{}
	service := NewRulesetService(repository)
	err := service.CreateRuleset(context.Background(), &models.Ruleset{
		Version: 1, ContentChecksum: "checksum", ConfigSnapshot: map[string]any{"rules": []any{}},
	})
	if err == nil {
		t.Fatal("CreateRuleset() error = nil, want invalid fixed-shape snapshot")
	}
	if repository.active != nil {
		t.Fatal("invalid ruleset was persisted")
	}
}
