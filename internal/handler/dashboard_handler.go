package handler

import (
	"net/http"

	"vigilant/internal/service"

	"github.com/gin-gonic/gin"
)

type DashboardHandler struct {
	dashboard service.DashboardService
}

func NewDashboardHandler(dashboard service.DashboardService) *DashboardHandler {
	return &DashboardHandler{dashboard: dashboard}
}

func (h *DashboardHandler) GetSummary(c *gin.Context) {
	summary, err := h.dashboard.GetSummary(c.Request.Context())
	if err != nil {
		respondWithError(c, http.StatusInternalServerError, "could not load dashboard summary")
		return
	}
	c.JSON(http.StatusOK, summary)
}
