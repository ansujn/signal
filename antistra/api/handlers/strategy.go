package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"antistra/internal/models"
	"antistra/internal/store"
	"antistra/internal/strategy/dag"
	"antistra/internal/strategy/runtime"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type StrategyHandler struct {
	store store.StrategyStore
}

func NewStrategyHandler(s store.StrategyStore) *StrategyHandler {
	return &StrategyHandler{
		store: s,
	}
}

func (h *StrategyHandler) RegisterRoutes(e *echo.Echo) {
	g := e.Group("/strategies")
	g.POST("", h.CreateStrategy)
	g.GET("", h.ListStrategies)
	g.GET("/:id", h.GetStrategy)
	g.PATCH("/:id/status", h.UpdateStatus)
	g.POST("/:id/evaluate", h.EvaluateStrategy)
}

// CreateStrategyRequest payload
type CreateStrategyRequest struct {
	Name string          `json:"name"`
	DAG  json.RawMessage `json:"dag"`
}

func (h *StrategyHandler) CreateStrategy(c echo.Context) error {
	var req CreateStrategyRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid json"})
	}

	// Validate DAG
	graph, err := dag.Parse(req.DAG)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid dag format: " + err.Error()})
	}
	if err := dag.Validate(graph); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid dag logic: " + err.Error()})
	}

	id := uuid.New().String()
	strat := models.Strategy{
		ID:        id,
		Name:      req.Name,
		Version:   1,
		DAG:       graph,
		Status:    models.StrategyStatusDraft,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := h.store.Create(c.Request().Context(), &strat); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to save strategy"})
	}
	return c.JSON(http.StatusCreated, strat)
}

func (h *StrategyHandler) GetStrategy(c echo.Context) error {
	id := c.Param("id")
	strat, err := h.store.Get(c.Request().Context(), id)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "not found"})
	}
	return c.JSON(http.StatusOK, strat)
}

func (h *StrategyHandler) ListStrategies(c echo.Context) error {
	list, err := h.store.List(c.Request().Context())
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to list strategies"})
	}
	return c.JSON(http.StatusOK, list)
}

type UpdateStatusRequest struct {
	Status string `json:"status"`
}

func (h *StrategyHandler) UpdateStatus(c echo.Context) error {
	id := c.Param("id")
	var req UpdateStatusRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid json"})
	}

	status := models.StrategyStatus(req.Status)
	if status != models.StrategyStatusActive && status != models.StrategyStatusPaused && status != models.StrategyStatusDraft {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid status"})
	}

	if err := h.store.UpdateStatus(c.Request().Context(), id, status); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"status": "updated"})
}

type EvaluateRequest struct {
	Price  float64 `json:"price"`
	Volume float64 `json:"volume,omitempty"`
}

func (h *StrategyHandler) EvaluateStrategy(c echo.Context) error {
	id := c.Param("id")
	strat, err := h.store.Get(c.Request().Context(), id)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "not found"})
	}

	var req EvaluateRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid input"})
	}

	// 1. Graph is already parsed
	graph := strat.DAG

	// 2. Load Runtime
	// NOTE: In a real system, the runtime is persistent to maintain state (indicators).
	// For this stateless dry-run endpoint, we create a fresh runtime.
	// This means indicators like SMA won't have history and might fail.
	// Ideally we accept a LIST of ticks to build history.

	rt, _ := runtime.NewRuntime(strat.ID, graph)

	// 3. Evaluate
	tick := models.Tick{
		Symbol:    "TEST",
		Price:     req.Price,
		Volume:    req.Volume,
		Timestamp: time.Now(),
	}

	sig, err := rt.Evaluate(tick)
	if err != nil {
		// e.g. "not enough data"
		return c.JSON(http.StatusOK, map[string]interface{}{
			"signal": nil,
			"error":  err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"signal": sig,
	})
}
