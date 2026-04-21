package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"mf-analytics/internal/model"
	"mf-analytics/internal/repository"
)

type mockRepo struct {
	repository.Repository
	funds []model.Fund
}

func (m *mockRepo) GetFunds(ctx context.Context, category, amc string) ([]model.Fund, error) {
	return m.funds, nil
}

func TestGetFunds(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := &mockRepo{
		funds: []model.Fund{
			{SchemeCode: 1000, SchemeName: "Test Fund"},
		},
	}
	h := NewHandler(repo, nil)

	r := gin.Default()
	r.GET("/funds", h.GetFunds)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/funds", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}

	var funds []model.Fund
	json.Unmarshal(w.Body.Bytes(), &funds)
	if len(funds) != 1 || funds[0].SchemeCode != 1000 {
		t.Errorf("unexpected response: %v", funds)
	}
}
