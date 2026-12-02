package antifraud

import (
	"encoding/json"
	"errors"
	"testing"
)

func snapshotMap(t *testing.T, config Config) map[string]any {
	t.Helper()
	encoded, err := json.Marshal(SnapshotFromConfig(config))
	if err != nil {
		t.Fatal(err)
	}
	var snapshot map[string]any
	if err := json.Unmarshal(encoded, &snapshot); err != nil {
		t.Fatal(err)
	}
	return snapshot
}

func TestNewEngineFromSnapshotUsesPersistedParameters(t *testing.T) {
	config := DefaultConfig()
	config.ReviewAmountMinor = 25_000
	config.ReviewScore = 250
	engine, err := NewEngineFromSnapshot(snapshotMap(t, config))
	if err != nil {
		t.Fatalf("NewEngineFromSnapshot() error = %v", err)
	}
	transaction := testTransaction()
	transaction.AmountMinor = 25_000
	decision, err := engine.Evaluate(transaction, Context{})
	if err != nil {
		t.Fatalf("Evaluate() error = %v", err)
	}
	if decision.Verdict != VerdictReview || decision.Score != 250 || !hasRule(decision, RuleAmountReview) {
		t.Fatalf("Evaluate() = %+v, want persisted REVIEW score 250", decision)
	}
}

func TestConfigFromSnapshotRejectsArbitraryRuleBlocks(t *testing.T) {
	snapshot := snapshotMap(t, DefaultConfig())
	snapshot["rules"] = []any{map[string]any{"code": "CUSTOM"}}
	if _, err := ConfigFromSnapshot(snapshot); !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("ConfigFromSnapshot() error = %v, want ErrInvalidConfig", err)
	}
}

func TestConfigFromSnapshotRejectsMissingParameters(t *testing.T) {
	snapshot := snapshotMap(t, DefaultConfig())
	delete(snapshot, "cross_border_score")
	if _, err := ConfigFromSnapshot(snapshot); !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("ConfigFromSnapshot() error = %v, want ErrInvalidConfig", err)
	}
}
