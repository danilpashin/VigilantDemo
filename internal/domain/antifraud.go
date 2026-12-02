package domain

import "vigilant/internal/antifraud"

type AntifraudEvaluateDTO struct {
	Transaction antifraud.Transaction `json:"transaction" binding:"required"`
	Context     antifraud.Context     `json:"context"`
}
