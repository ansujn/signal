package handlers

import (
	"net/http"
	"strconv"

	"antistra/internal/store"

	"github.com/labstack/echo/v4"
)

type MarketHandler struct {
	store store.MarketStore
}

func NewMarketHandler(s store.MarketStore) *MarketHandler {
	return &MarketHandler{store: s}
}

func (h *MarketHandler) GetBars(c echo.Context) error {
	symbol := c.QueryParam("symbol")
	limitStr := c.QueryParam("limit")

	if symbol == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "symbol is required"})
	}

	limit := 100 // default
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	if limit > 1000 {
		limit = 1000
	}

	bars, err := h.store.GetRecentBars(c.Request().Context(), symbol, limit)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to fetch bars"})
	}

	return c.JSON(http.StatusOK, bars)
}
func (h *MarketHandler) GetSymbols(c echo.Context) error {
	symbols, err := h.store.ListSymbols(c.Request().Context())
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to list symbols"})
	}
	return c.JSON(http.StatusOK, symbols)
}
