package handler

import (
	"errors"
	"net/http"

	"vigilant/internal/antifraud"
	"vigilant/internal/domain"
	"vigilant/internal/models"
	"vigilant/internal/service"

	"github.com/gin-gonic/gin"
)

type RulesetHandler struct{ rulesets service.RulesetService }

func NewRulesetHandler(rulesets service.RulesetService) *RulesetHandler {
	return &RulesetHandler{rulesets: rulesets}
}

func (h *RulesetHandler) CreateRuleset(c *gin.Context) {
	var request domain.RulesetDTO
	if err := c.ShouldBindJSON(&request); err != nil {
		respondWithError(c, http.StatusBadRequest, "invalid request body")
		return
	}
	ruleset := &models.Ruleset{
		Version: request.Version, ContentChecksum: request.ContentChecksum,
		ConfigSnapshot: request.ConfigSnapshot, ActivatedAt: request.ActivatedAt,
		DeactivatedAt: request.DeactivatedAt,
	}
	if err := h.rulesets.CreateRuleset(c.Request.Context(), ruleset); err != nil {
		if errors.Is(err, antifraud.ErrInvalidConfig) {
			respondWithError(c, http.StatusBadRequest, err.Error())
			return
		}
		respondWithError(c, http.StatusInternalServerError, "could not create ruleset")
		return
	}
	c.JSON(http.StatusCreated, ruleset)
}

func (h *RulesetHandler) ListRulesets(c *gin.Context) {
	rulesets, err := h.rulesets.ListRulesets(c.Request.Context())
	if err != nil {
		respondWithError(c, http.StatusInternalServerError, "could not list rulesets")
		return
	}
	c.JSON(http.StatusOK, rulesets)
}

func (h *RulesetHandler) Evaluate(c *gin.Context) {
	var request domain.AntifraudEvaluateDTO
	if err := c.ShouldBindJSON(&request); err != nil {
		respondWithError(c, http.StatusBadRequest, "invalid request body")
		return
	}
	version, decision, err := h.rulesets.Evaluate(c.Request.Context(), request.Transaction, request.Context)
	if err != nil {
		if errors.Is(err, antifraud.ErrInvalidTransaction) || errors.Is(err, antifraud.ErrCurrencyMismatch) {
			respondWithError(c, http.StatusBadRequest, err.Error())
			return
		}
		respondWithError(c, http.StatusServiceUnavailable, "could not evaluate transaction using the active ruleset")
		return
	}
	c.JSON(http.StatusOK, gin.H{"ruleset_version": version, "decision": decision})
}
