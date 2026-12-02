package antifraud

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
)

type Verdict string

const (
	VerdictAllow  Verdict = "ALLOW"
	VerdictReview Verdict = "REVIEW"
	VerdictBlock  Verdict = "BLOCK"
)

type RuleCode string

const (
	RuleInactiveCard     RuleCode = "INACTIVE_CARD"
	RuleInactiveCustomer RuleCode = "INACTIVE_CUSTOMER"
	RuleBlockedMerchant  RuleCode = "BLOCKED_MERCHANT"
	RuleHighRiskMerchant RuleCode = "HIGH_RISK_MERCHANT"
	RuleAmountReview     RuleCode = "AMOUNT_REVIEW_THRESHOLD"
	RuleAmountBlock      RuleCode = "AMOUNT_BLOCK_THRESHOLD"
	RuleCardVelocity     RuleCode = "CARD_VELOCITY"
	RuleUnusualAmount    RuleCode = "UNUSUAL_AMOUNT"
	RuleCrossBorder      RuleCode = "CROSS_BORDER"
)

type Transaction struct {
	ID          string    `json:"id,omitempty"`
	CustomerID  string    `json:"customer_id"`
	CardID      string    `json:"card_id"`
	OccurredAt  time.Time `json:"occurred_at"`
	AmountMinor int64     `json:"amount_minor"`
	Currency    string    `json:"currency"`
}

type Context struct {
	CardStatus           string        `json:"card_status,omitempty"`
	CustomerStatus       string        `json:"customer_status,omitempty"`
	MerchantRiskStatus   string        `json:"merchant_risk_status,omitempty"`
	CustomerHomeCountry  string        `json:"customer_home_country,omitempty"`
	TransactionCountry   string        `json:"transaction_country,omitempty"`
	PreviousTransactions []Transaction `json:"previous_transactions,omitempty"`
}

type Config struct {
	AmountCurrency          string
	ReviewScore             int
	BlockScore              int
	ReviewAmountMinor       int64
	BlockAmountMinor        int64
	CardVelocityLimit       int
	CardVelocityWindow      time.Duration
	MinimumAmountHistory    int
	UnusualAmountMultiplier float64
	HighRiskMerchantScore   int
	CardVelocityScore       int
	UnusualAmountScore      int
	CrossBorderScore        int
}

func DefaultConfig() Config {
	return Config{
		AmountCurrency:          "RUB",
		ReviewScore:             500,
		BlockScore:              800,
		ReviewAmountMinor:       10_000_000, // 100,000 RUB
		BlockAmountMinor:        50_000_000, // 500,000 RUB
		CardVelocityLimit:       5,
		CardVelocityWindow:      10 * time.Minute,
		MinimumAmountHistory:    3,
		UnusualAmountMultiplier: 5,
		HighRiskMerchantScore:   300,
		CardVelocityScore:       350,
		UnusualAmountScore:      250,
		CrossBorderScore:        200,
	}
}

type RuleHit struct {
	Code    RuleCode `json:"code"`
	Score   int      `json:"score"`
	Message string   `json:"message"`
}

type Decision struct {
	Verdict Verdict   `json:"verdict"`
	Score   int       `json:"risk_score"`
	Hits    []RuleHit `json:"rule_hits"`
}

type Engine struct {
	config Config
}

var (
	ErrInvalidConfig      = errors.New("invalid antifraud configuration")
	ErrInvalidTransaction = errors.New("invalid transaction")
	ErrCurrencyMismatch   = errors.New("transaction currency does not match configured currency")
)

func NewEngine(config Config) (*Engine, error) {
	if !validCurrency(config.AmountCurrency) || config.ReviewScore < 1 || config.BlockScore > 1000 || config.ReviewScore >= config.BlockScore ||
		config.BlockScore < 1 || config.ReviewAmountMinor < 1 || config.BlockAmountMinor <= config.ReviewAmountMinor ||
		config.CardVelocityLimit < 2 || config.CardVelocityWindow <= 0 || config.MinimumAmountHistory < 1 ||
		math.IsNaN(config.UnusualAmountMultiplier) || math.IsInf(config.UnusualAmountMultiplier, 0) || config.UnusualAmountMultiplier <= 1 {
		return nil, fmt.Errorf("%w: amount currency, thresholds, velocity settings, or amount multiplier are invalid", ErrInvalidConfig)
	}
	for name, score := range map[string]int{
		"high-risk merchant": config.HighRiskMerchantScore,
		"card velocity":      config.CardVelocityScore,
		"unusual amount":     config.UnusualAmountScore,
		"cross-border":       config.CrossBorderScore,
	} {
		if score < 0 || score > 1000 {
			return nil, fmt.Errorf("%w: %s score must be between 0 and 1000", ErrInvalidConfig, name)
		}
	}
	return &Engine{config: config}, nil
}

func NewDefaultEngine() *Engine {
	engine, err := NewEngine(DefaultConfig())
	if err != nil {
		panic(err)
	}
	return engine
}

func (e *Engine) Evaluate(transaction Transaction, data Context) (Decision, error) {
	if e == nil {
		return Decision{}, fmt.Errorf("%w: engine is nil", ErrInvalidConfig)
	}
	if err := validateTransaction(transaction); err != nil {
		return Decision{}, err
	}
	if transaction.Currency != e.config.AmountCurrency {
		return Decision{}, fmt.Errorf("%w: expected %s, got %s", ErrCurrencyMismatch, e.config.AmountCurrency, transaction.Currency)
	}

	decision := Decision{Verdict: VerdictAllow, Hits: make([]RuleHit, 0)}
	hardBlock := false
	addHit := func(code RuleCode, score int, message string, block bool) {
		decision.Hits = append(decision.Hits, RuleHit{Code: code, Score: score, Message: message})
		if score >= 1000-decision.Score {
			decision.Score = 1000
		} else {
			decision.Score += score
		}
		hardBlock = hardBlock || block
	}

	if status := normalized(data.CardStatus); status != "" && status != "ACTIVE" {
		addHit(RuleInactiveCard, 1000, "card is not active", true)
	}
	if status := normalized(data.CustomerStatus); status != "" && status != "ACTIVE" {
		addHit(RuleInactiveCustomer, 1000, "customer is not active", true)
	}
	switch normalized(data.MerchantRiskStatus) {
	case "BLOCKED":
		addHit(RuleBlockedMerchant, 1000, "merchant is blocked", true)
	case "HIGH_RISK":
		if e.config.HighRiskMerchantScore > 0 {
			addHit(RuleHighRiskMerchant, e.config.HighRiskMerchantScore, "merchant is marked high risk", false)
		}
	}

	if transaction.AmountMinor >= e.config.BlockAmountMinor {
		addHit(RuleAmountBlock, 1000, "amount exceeds the blocking threshold", true)
	} else if transaction.AmountMinor >= e.config.ReviewAmountMinor {
		addHit(RuleAmountReview, e.config.ReviewScore, "amount reaches the review threshold", false)
	}

	if e.config.CardVelocityScore > 0 && e.cardVelocityExceeded(transaction, data.PreviousTransactions) {
		addHit(RuleCardVelocity, e.config.CardVelocityScore, "too many attempts on this card in the configured time window", false)
	}
	if e.config.UnusualAmountScore > 0 && e.unusualAmount(transaction, data.PreviousTransactions) {
		addHit(RuleUnusualAmount, e.config.UnusualAmountScore, "amount is unusually high compared with this card's transaction history", false)
	}
	if e.config.CrossBorderScore > 0 && data.CustomerHomeCountry != "" && data.TransactionCountry != "" &&
		!strings.EqualFold(strings.TrimSpace(data.CustomerHomeCountry), strings.TrimSpace(data.TransactionCountry)) {
		addHit(RuleCrossBorder, e.config.CrossBorderScore, "transaction country differs from the customer's home country", false)
	}

	if hardBlock || decision.Score >= e.config.BlockScore {
		decision.Verdict = VerdictBlock
	} else if decision.Score >= e.config.ReviewScore {
		decision.Verdict = VerdictReview
	}
	return decision, nil
}

func validateTransaction(transaction Transaction) error {
	if strings.TrimSpace(transaction.CustomerID) == "" || strings.TrimSpace(transaction.CardID) == "" ||
		transaction.OccurredAt.IsZero() || transaction.AmountMinor <= 0 || !validCurrency(transaction.Currency) {
		return fmt.Errorf("%w: customer, card, positive amount, timestamp, and uppercase three-letter currency are required", ErrInvalidTransaction)
	}
	return nil
}

func validCurrency(currency string) bool {
	if len(currency) != 3 {
		return false
	}
	for _, char := range currency {
		if char < 'A' || char > 'Z' {
			return false
		}
	}
	return true
}

func normalized(value string) string { return strings.ToUpper(strings.TrimSpace(value)) }

func (e *Engine) cardVelocityExceeded(transaction Transaction, history []Transaction) bool {
	cutoff := transaction.OccurredAt.Add(-e.config.CardVelocityWindow)
	count := 1
	for _, previous := range history {
		if previous.CardID == transaction.CardID && previous.OccurredAt.After(cutoff) &&
			previous.OccurredAt.Before(transaction.OccurredAt) {
			count++
			if count >= e.config.CardVelocityLimit {
				return true
			}
		}
	}
	return count >= e.config.CardVelocityLimit
}

func (e *Engine) unusualAmount(transaction Transaction, history []Transaction) bool {
	count := 0
	average := 0.0
	for _, previous := range history {
		if previous.CardID != transaction.CardID || previous.Currency != transaction.Currency ||
			previous.AmountMinor <= 0 || !previous.OccurredAt.Before(transaction.OccurredAt) {
			continue
		}
		count++
		average += (float64(previous.AmountMinor) - average) / float64(count)
	}
	return count >= e.config.MinimumAmountHistory && float64(transaction.AmountMinor) > average*e.config.UnusualAmountMultiplier
}
