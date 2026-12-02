package antifraud

import (
	"errors"
	"testing"
	"time"
)

var testTime = time.Date(2026, time.January, 2, 12, 0, 0, 0, time.UTC)

func testTransaction() Transaction {
	return Transaction{
		ID: "tx-1", CustomerID: "customer-1", CardID: "card-1",
		OccurredAt: testTime, AmountMinor: kopecks(10), Currency: "RUB",
	}
}

func kopecks(rubles int64) int64 { return rubles * 100 }

func mustEngine(t *testing.T, config Config) *Engine {
	t.Helper()
	engine, err := NewEngine(config)
	if err != nil {
		t.Fatalf("NewEngine() error = %v", err)
	}
	return engine
}

func hasRule(decision Decision, code RuleCode) bool {
	for _, hit := range decision.Hits {
		if hit.Code == code {
			return true
		}
	}
	return false
}

func TestEvaluateAllowsOrdinaryTransaction(t *testing.T) {
	decision, err := NewDefaultEngine().Evaluate(testTransaction(), Context{
		CardStatus: "ACTIVE", CustomerStatus: "ACTIVE", MerchantRiskStatus: "VERIFIED",
	})
	if err != nil {
		t.Fatalf("Evaluate() error = %v", err)
	}
	if decision.Verdict != VerdictAllow || decision.Score != 0 || len(decision.Hits) != 0 {
		t.Fatalf("Evaluate() = %+v, want clean ALLOW decision", decision)
	}
}

func TestEvaluateHardBlockRules(t *testing.T) {
	tests := []struct {
		name    string
		context Context
		amount  int64
		want    RuleCode
	}{
		{name: "inactive card", context: Context{CardStatus: "BLOCKED"}, want: RuleInactiveCard},
		{name: "inactive customer", context: Context{CustomerStatus: "RESTRICTED"}, want: RuleInactiveCustomer},
		{name: "blocked merchant", context: Context{MerchantRiskStatus: "BLOCKED"}, want: RuleBlockedMerchant},
		{name: "amount limit", amount: DefaultConfig().BlockAmountMinor, want: RuleAmountBlock},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			transaction := testTransaction()
			if test.amount != 0 {
				transaction.AmountMinor = test.amount
			}
			decision, err := NewDefaultEngine().Evaluate(transaction, test.context)
			if err != nil {
				t.Fatalf("Evaluate() error = %v", err)
			}
			if decision.Verdict != VerdictBlock || decision.Score != 1000 || !hasRule(decision, test.want) {
				t.Fatalf("Evaluate() = %+v, want BLOCK with rule %q", decision, test.want)
			}
		})
	}
}

func TestDefaultAmountThresholdsAreRubleKopecks(t *testing.T) {
	config := DefaultConfig()
	if config.AmountCurrency != "RUB" {
		t.Fatalf("DefaultConfig().AmountCurrency = %q, want RUB", config.AmountCurrency)
	}
	if config.ReviewAmountMinor != kopecks(100_000) {
		t.Errorf("review threshold = %d kopecks, want %d (100,000 RUB)", config.ReviewAmountMinor, kopecks(100_000))
	}
	if config.BlockAmountMinor != kopecks(500_000) {
		t.Errorf("block threshold = %d kopecks, want %d (500,000 RUB)", config.BlockAmountMinor, kopecks(500_000))
	}
}

func TestEvaluateThresholdsAreInclusive(t *testing.T) {
	config := DefaultConfig()
	engine := mustEngine(t, config)

	transaction := testTransaction()
	transaction.AmountMinor = config.ReviewAmountMinor - 1 // 99,999.99 RUB
	decision, err := engine.Evaluate(transaction, Context{})
	if err != nil || decision.Verdict != VerdictAllow || hasRule(decision, RuleAmountReview) {
		t.Fatalf("below review threshold: decision=%+v, err=%v", decision, err)
	}

	transaction.AmountMinor = config.ReviewAmountMinor
	decision, err = engine.Evaluate(transaction, Context{})
	if err != nil || decision.Verdict != VerdictReview || decision.Score != config.ReviewScore || !hasRule(decision, RuleAmountReview) {
		t.Fatalf("at review threshold: decision=%+v, err=%v", decision, err)
	}

	transaction.AmountMinor = config.BlockAmountMinor - 1 // 499,999.99 RUB
	decision, err = engine.Evaluate(transaction, Context{})
	if err != nil || decision.Verdict != VerdictReview || hasRule(decision, RuleAmountBlock) {
		t.Fatalf("below block threshold: decision=%+v, err=%v", decision, err)
	}
}

func TestEvaluateCombinesSignalsAndCapsScore(t *testing.T) {
	decision, err := NewDefaultEngine().Evaluate(testTransaction(), Context{
		MerchantRiskStatus: "HIGH_RISK", CustomerHomeCountry: "RU", TransactionCountry: "KZ",
	})
	if err != nil {
		t.Fatalf("Evaluate() error = %v", err)
	}
	if decision.Verdict != VerdictReview || decision.Score != 500 || len(decision.Hits) != 2 {
		t.Fatalf("Evaluate() = %+v, want REVIEW score 500 with two hits", decision)
	}

	decision, err = NewDefaultEngine().Evaluate(testTransaction(), Context{
		MerchantRiskStatus: "HIGH_RISK", CustomerHomeCountry: "RU", TransactionCountry: "KZ",
		CardStatus: "EXPIRED",
	})
	if err != nil {
		t.Fatalf("Evaluate() error = %v", err)
	}
	if decision.Verdict != VerdictBlock || decision.Score != 1000 {
		t.Fatalf("hard block should dominate and cap score, got %+v", decision)
	}
}

func TestEvaluateCardVelocityUsesRollingWindowAndSameCard(t *testing.T) {
	engine := NewDefaultEngine()
	transaction := testTransaction()
	withinWindow := []Transaction{
		{CardID: "card-1", OccurredAt: testTime.Add(-9 * time.Minute)},
		{CardID: "card-1", OccurredAt: testTime.Add(-8 * time.Minute)},
		{CardID: "card-1", OccurredAt: testTime.Add(-7 * time.Minute)},
		{CardID: "card-1", OccurredAt: testTime.Add(-6 * time.Minute)},
		{CardID: "another-card", OccurredAt: testTime.Add(-time.Minute)},
	}
	decision, err := engine.Evaluate(transaction, Context{PreviousTransactions: withinWindow})
	if err != nil {
		t.Fatalf("Evaluate() error = %v", err)
	}
	if !hasRule(decision, RuleCardVelocity) || decision.Score != DefaultConfig().CardVelocityScore {
		t.Fatalf("velocity signal missing: %+v", decision)
	}

	boundaryOnly := []Transaction{
		{CardID: "card-1", OccurredAt: testTime.Add(-10 * time.Minute)},
		{CardID: "card-1", OccurredAt: testTime.Add(-9 * time.Minute)},
		{CardID: "card-1", OccurredAt: testTime.Add(-8 * time.Minute)},
	}
	decision, err = engine.Evaluate(transaction, Context{PreviousTransactions: boundaryOnly})
	if err != nil {
		t.Fatalf("Evaluate() error = %v", err)
	}
	if hasRule(decision, RuleCardVelocity) {
		t.Fatalf("transactions at the window boundary must not count: %+v", decision)
	}
}

func TestEvaluateDetectsUnusuallyLargeAmountFromSufficientHistory(t *testing.T) {
	transaction := testTransaction()
	transaction.AmountMinor = kopecks(600)
	history := []Transaction{
		{CardID: "card-1", Currency: "RUB", AmountMinor: kopecks(100), OccurredAt: testTime.Add(-time.Hour)},
		{CardID: "card-1", Currency: "RUB", AmountMinor: kopecks(100), OccurredAt: testTime.Add(-2 * time.Hour)},
		{CardID: "card-1", Currency: "RUB", AmountMinor: kopecks(100), OccurredAt: testTime.Add(-3 * time.Hour)},
		{CardID: "card-1", Currency: "EUR", AmountMinor: kopecks(100_000), OccurredAt: testTime.Add(-4 * time.Hour)},
		{CardID: "another-card", Currency: "RUB", AmountMinor: kopecks(100_000), OccurredAt: testTime.Add(-5 * time.Hour)},
	}
	decision, err := NewDefaultEngine().Evaluate(transaction, Context{PreviousTransactions: history})
	if err != nil {
		t.Fatalf("Evaluate() error = %v", err)
	}
	if !hasRule(decision, RuleUnusualAmount) || decision.Score != DefaultConfig().UnusualAmountScore {
		t.Fatalf("unusual amount signal missing: %+v", decision)
	}

	decision, err = NewDefaultEngine().Evaluate(transaction, Context{PreviousTransactions: history[:2]})
	if err != nil {
		t.Fatalf("Evaluate() error = %v", err)
	}
	if hasRule(decision, RuleUnusualAmount) {
		t.Fatalf("insufficient history must not trigger the rule: %+v", decision)
	}
}

func TestEvaluateRejectsCurrencyWithoutConfiguredThresholds(t *testing.T) {
	transaction := testTransaction()
	transaction.Currency = "USD"
	if _, err := NewDefaultEngine().Evaluate(transaction, Context{}); !errors.Is(err, ErrCurrencyMismatch) {
		t.Fatalf("Evaluate() error = %v, want ErrCurrencyMismatch", err)
	}
}

func TestEvaluateRejectsInvalidTransactions(t *testing.T) {
	valid := testTransaction()
	tests := []struct {
		name   string
		mutate func(*Transaction)
	}{
		{name: "missing customer", mutate: func(tx *Transaction) { tx.CustomerID = " " }},
		{name: "missing card", mutate: func(tx *Transaction) { tx.CardID = "" }},
		{name: "zero amount", mutate: func(tx *Transaction) { tx.AmountMinor = 0 }},
		{name: "negative amount", mutate: func(tx *Transaction) { tx.AmountMinor = -1 }},
		{name: "missing timestamp", mutate: func(tx *Transaction) { tx.OccurredAt = time.Time{} }},
		{name: "lowercase currency", mutate: func(tx *Transaction) { tx.Currency = "usd" }},
		{name: "invalid currency", mutate: func(tx *Transaction) { tx.Currency = "U$D" }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			transaction := valid
			test.mutate(&transaction)
			if _, err := NewDefaultEngine().Evaluate(transaction, Context{}); !errors.Is(err, ErrInvalidTransaction) {
				t.Fatalf("Evaluate() error = %v, want ErrInvalidTransaction", err)
			}
		})
	}
}

func TestNewEngineRejectsInvalidConfiguration(t *testing.T) {
	tests := []struct {
		name   string
		update func(*Config)
	}{
		{name: "review score after block score", update: func(c *Config) { c.ReviewScore = c.BlockScore }},
		{name: "amount thresholds reversed", update: func(c *Config) { c.BlockAmountMinor = c.ReviewAmountMinor }},
		{name: "nonpositive velocity window", update: func(c *Config) { c.CardVelocityWindow = 0 }},
		{name: "invalid amount multiplier", update: func(c *Config) { c.UnusualAmountMultiplier = 1 }},
		{name: "out of range rule score", update: func(c *Config) { c.CrossBorderScore = 1001 }},
		{name: "invalid threshold currency", update: func(c *Config) { c.AmountCurrency = "rur" }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			config := DefaultConfig()
			test.update(&config)
			if _, err := NewEngine(config); !errors.Is(err, ErrInvalidConfig) {
				t.Fatalf("NewEngine() error = %v, want ErrInvalidConfig", err)
			}
		})
	}
}
