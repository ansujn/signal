package handlers_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"antistra/api/handlers"
	"antistra/internal/models"

	"github.com/labstack/echo/v4"
)

// MockStore implements store.StrategyStore
type MockStore struct {
	strategies map[string]models.Strategy
}

func NewMockStore() *MockStore {
	return &MockStore{strategies: make(map[string]models.Strategy)}
}

func (m *MockStore) Create(ctx context.Context, s *models.Strategy) error {
	m.strategies[s.ID] = *s
	return nil
}

func (m *MockStore) Get(ctx context.Context, id string) (*models.Strategy, error) {
	if s, ok := m.strategies[id]; ok {
		return &s, nil
	}
	return nil, echo.ErrNotFound
}

func (m *MockStore) List(ctx context.Context) ([]*models.Strategy, error) {
	var list []*models.Strategy
	for _, s := range m.strategies {
		list = append(list, &s)
	}
	return list, nil
}

func (m *MockStore) UpdateStatus(ctx context.Context, id string, status models.StrategyStatus) error {
	if s, ok := m.strategies[id]; ok {
		s.Status = status
		m.strategies[id] = s
		return nil
	}
	return echo.ErrNotFound
}

func TestCreateStrategy(t *testing.T) {
	e := echo.New()
	mockStore := NewMockStore()
	h := handlers.NewStrategyHandler(mockStore)

	// Valid Strategy JSON
	body := `
	{
		"name": "Test Strat",
		"dag": {
			"nodes": [
				{ "id": "1", "type": "INPUT", "params": {"field": "price"} },
				{ "id": "2", "type": "ACTION", "inputs": ["1"], "params": {"side": "BUY"} }
			]
		}
	}`

	req := httptest.NewRequest(http.MethodPost, "/strategies", strings.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	if err := h.CreateStrategy(c); err != nil {
		t.Fatalf("Handler failed: %v", err)
	}

	if rec.Code != http.StatusCreated {
		t.Errorf("Expected 201 Created, got %d", rec.Code)
		t.Logf("Response: %s", rec.Body.String())
	}

	// Check if stored
	var resp map[string]interface{}
	json.Unmarshal(rec.Body.Bytes(), &resp)
	id, _ := resp["id"].(string)

	if id == "" {
		t.Error("Expected ID in response")
	}
}
