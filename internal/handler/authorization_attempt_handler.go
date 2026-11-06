package handler

import (
	"net/http"
	"uuid"

	"vigilant/internal/domain"
	"vigilant/internal/models"
	"vigilant/internal/service"

	"github.com/gin-gonic/gin"
)

type AuthorizationAttemptHandler struct {
	authorizationAttempts service.AuthorizationAttemptService
}

func NewAuthorizationAttemptHandler(authorizationAttempts service.AuthorizationAttemptService) *AuthorizationAttemptHandler {
	return &AuthorizationAttemptHandler{authorizationAttempts: authorizationAttempts}
}

func (h *AuthorizationAttemptHandler) CreateAuthorizationAttempt(c *gin.Context) {
	var request domain.AuthorizationAttemptDTO
	if err := c.ShouldBindJSON(&request); err != nil {
		respondWithError(c, http.StatusBadRequest, "invalid request body")
		return
	}

	for _, id := range []struct {
		name  string
		value string
	}{{"authorization attempt", request.ID}, {"customer", request.CustomerID}, {"card", request.CardID}} {
		if id.value != "" {
			if _, err := uuid.Parse(id.value); err != nil {
				respondWithError(c, http.StatusBadRequest, "invalid "+id.name+" id")
				return
			}
		}
	}
	if request.MerchantID != nil {
		if _, err := uuid.Parse(*request.MerchantID); err != nil {
			respondWithError(c, http.StatusBadRequest, "invalid merchant id")
			return
		}
	}

	attempt := &models.AuthorizationAttempt{
		ID: request.ID, CustomerID: request.CustomerID, CardID: request.CardID,
		MerchantID: request.MerchantID, OccurredAt: request.OccurredAt,
		AmountMinor: request.AmountMinor, Currency: request.Currency,
	}
	if err := h.authorizationAttempts.CreateAuthorizationAttempt(c.Request.Context(), attempt); err != nil {
		respondWithError(c, http.StatusInternalServerError, "could not create authorization attempt")
		return
	}
	c.JSON(http.StatusCreated, attempt)
}

func (h *AuthorizationAttemptHandler) ListAuthorizationAttempts(c *gin.Context) {
	attempts, err := h.authorizationAttempts.ListAuthorizationAttempts(c.Request.Context())
	if err != nil {
		respondWithError(c, http.StatusInternalServerError, "could not list authorization attempts")
		return
	}
	c.JSON(http.StatusOK, attempts)
}
