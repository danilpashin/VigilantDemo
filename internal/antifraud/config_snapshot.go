package antifraud

import (
	"bytes"
	"encoding/json"
	"fmt"
	"time"
)

// RulesetConfig is the fixed, persisted shape of the antifraud engine settings.
// It intentionally models engine parameters only; it is not a user-defined rule DSL.
type RulesetConfig struct {
	AmountCurrency          string  `json:"amount_currency"`
	ReviewScore             int     `json:"review_score"`
	BlockScore              int     `json:"block_score"`
	ReviewAmountMinor       int64   `json:"review_amount_minor"`
	BlockAmountMinor        int64   `json:"block_amount_minor"`
	CardVelocityLimit       int     `json:"card_velocity_limit"`
	CardVelocityWindowSecs  int64   `json:"card_velocity_window_seconds"`
	MinimumAmountHistory    int     `json:"minimum_amount_history"`
	UnusualAmountMultiplier float64 `json:"unusual_amount_multiplier"`
	HighRiskMerchantScore   int     `json:"high_risk_merchant_score"`
	CardVelocityScore       int     `json:"card_velocity_score"`
	UnusualAmountScore      int     `json:"unusual_amount_score"`
	CrossBorderScore        int     `json:"cross_border_score"`
}

var rulesetConfigFields = []string{
	"amount_currency", "review_score", "block_score", "review_amount_minor", "block_amount_minor",
	"card_velocity_limit", "card_velocity_window_seconds", "minimum_amount_history",
	"unusual_amount_multiplier", "high_risk_merchant_score", "card_velocity_score",
	"unusual_amount_score", "cross_border_score",
}

func SnapshotFromConfig(config Config) RulesetConfig {
	return RulesetConfig{
		AmountCurrency: config.AmountCurrency, ReviewScore: config.ReviewScore, BlockScore: config.BlockScore,
		ReviewAmountMinor: config.ReviewAmountMinor, BlockAmountMinor: config.BlockAmountMinor,
		CardVelocityLimit: config.CardVelocityLimit, CardVelocityWindowSecs: int64(config.CardVelocityWindow.Seconds()),
		MinimumAmountHistory: config.MinimumAmountHistory, UnusualAmountMultiplier: config.UnusualAmountMultiplier,
		HighRiskMerchantScore: config.HighRiskMerchantScore, CardVelocityScore: config.CardVelocityScore,
		UnusualAmountScore: config.UnusualAmountScore, CrossBorderScore: config.CrossBorderScore,
	}
}

func (snapshot RulesetConfig) Config() Config {
	return Config{
		AmountCurrency: snapshot.AmountCurrency, ReviewScore: snapshot.ReviewScore, BlockScore: snapshot.BlockScore,
		ReviewAmountMinor: snapshot.ReviewAmountMinor, BlockAmountMinor: snapshot.BlockAmountMinor,
		CardVelocityLimit: snapshot.CardVelocityLimit, CardVelocityWindow: time.Duration(snapshot.CardVelocityWindowSecs) * time.Second,
		MinimumAmountHistory: snapshot.MinimumAmountHistory, UnusualAmountMultiplier: snapshot.UnusualAmountMultiplier,
		HighRiskMerchantScore: snapshot.HighRiskMerchantScore, CardVelocityScore: snapshot.CardVelocityScore,
		UnusualAmountScore: snapshot.UnusualAmountScore, CrossBorderScore: snapshot.CrossBorderScore,
	}
}

// ConfigFromSnapshot rejects missing or extra fields so every ruleset has the
// same fixed configuration shape and cannot silently introduce custom rules.
func ConfigFromSnapshot(value map[string]any) (Config, error) {
	if len(value) != len(rulesetConfigFields) {
		return Config{}, fmt.Errorf("%w: ruleset snapshot must contain exactly %d engine parameters", ErrInvalidConfig, len(rulesetConfigFields))
	}
	for _, field := range rulesetConfigFields {
		if _, ok := value[field]; !ok {
			return Config{}, fmt.Errorf("%w: missing ruleset parameter %q", ErrInvalidConfig, field)
		}
	}

	encoded, err := json.Marshal(value)
	if err != nil {
		return Config{}, fmt.Errorf("%w: encode ruleset snapshot: %v", ErrInvalidConfig, err)
	}
	var snapshot RulesetConfig
	decoder := json.NewDecoder(bytes.NewReader(encoded))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&snapshot); err != nil {
		return Config{}, fmt.Errorf("%w: decode ruleset snapshot: %v", ErrInvalidConfig, err)
	}
	const maxDurationSeconds = int64((1<<63 - 1) / int64(time.Second))
	if snapshot.CardVelocityWindowSecs <= 0 || snapshot.CardVelocityWindowSecs > maxDurationSeconds {
		return Config{}, fmt.Errorf("%w: card velocity window seconds are outside the supported range", ErrInvalidConfig)
	}
	config := snapshot.Config()
	if _, err := NewEngine(config); err != nil {
		return Config{}, err
	}
	return config, nil
}

func NewEngineFromSnapshot(value map[string]any) (*Engine, error) {
	config, err := ConfigFromSnapshot(value)
	if err != nil {
		return nil, err
	}
	return NewEngine(config)
}
