package handlers

import (
	"net/http"

	"antistra/internal/alerts"

	"github.com/labstack/echo/v4"
)

type AlertHandler struct {
	manager *alerts.AlertManager
}

func NewAlertHandler(am *alerts.AlertManager) *AlertHandler {
	return &AlertHandler{manager: am}
}

func (h *AlertHandler) ListAlerts(c echo.Context) error {

	// Quick hack: Return what we can or rely on modifying Manager to have GetHistory.
	// Let's assume I will add `GetHistory` to `manager.go` in next step or assuming direct access risks race.
	// I'll add GetHistory method now via multi_replace as well?
	// Parse limit/strategy_id from query params if needed
	strategyID := c.QueryParam("strategy_id")
	limit := 100 // Default limit

	signals, err := h.manager.GetHistory(c.Request().Context(), strategyID, limit)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to fetch alerts"})
	}
	return c.JSON(http.StatusOK, signals)
}
