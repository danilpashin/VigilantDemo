package models

import "time"

type AuthorizationAttempt struct {
	ID          string    `json:"id" gorm:"column:id;type:uuid;primaryKey"`
	CustomerID  string    `json:"customer_id" gorm:"column:customer_id;type:uuid;not null"`
	CardID      string    `json:"card_id" gorm:"column:card_id;type:uuid;not null"`
	MerchantID  *string   `json:"merchant_id" gorm:"column:merchant_id;type:uuid"`
	OccurredAt  time.Time `json:"occurred_at" gorm:"column:occurred_at;not null"`
	AmountMinor int64     `json:"amount_minor" gorm:"column:amount_minor;not null"`
	Currency    string    `json:"currency" gorm:"column:currency;type:char(3);not null"`
	CreatedAt   time.Time `json:"created_at" gorm:"column:created_at"`
}

func (AuthorizationAttempt) TableName() string { return "authorization_attempts" }
