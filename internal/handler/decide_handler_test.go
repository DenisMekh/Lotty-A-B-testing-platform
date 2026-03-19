package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lotty-org/lotty/internal/domain"
	"github.com/lotty-org/lotty/internal/usecase"
)

type mockDecideFlagRepo struct {
	flags map[string]domain.FeatureFlag
}

func (m *mockDecideFlagRepo) Create(_ context.Context, _ *domain.FeatureFlag) error { return nil }
func (m *mockDecideFlagRepo) GetByKey(_ context.Context, key string) (*domain.FeatureFlag, error) {
	if f, ok := m.flags[key]; ok {
		return &f, nil
	}
	return nil, nil
}

func (m *mockDecideFlagRepo) GetByKeys(_ context.Context, keys []string) ([]domain.FeatureFlag, error) {
	var out []domain.FeatureFlag
	for _, k := range keys {
		if f, ok := m.flags[k]; ok {
			out = append(out, f)
		}
	}
	return out, nil
}
func (m *mockDecideFlagRepo) List(_ context.Context) ([]domain.FeatureFlag, error) { return nil, nil }
func (m *mockDecideFlagRepo) UpdateDefault(_ context.Context, _ string, _ interface{}) error {
	return nil
}
func (m *mockDecideFlagRepo) Update(_ context.Context, _ *domain.FeatureFlag) error { return nil }
func (m *mockDecideFlagRepo) Delete(_ context.Context, _ string) error              { return nil }

type mockDecideExpRepo struct{ experiments []domain.Experiment }

func (m *mockDecideExpRepo) Create(_ context.Context, _ *domain.Experiment) error { return nil }
func (m *mockDecideExpRepo) GetByID(_ context.Context, _ string) (*domain.Experiment, error) {
	return nil, nil
}
func (m *mockDecideExpRepo) List(_ context.Context) ([]domain.Experiment, error)  { return nil, nil }
func (m *mockDecideExpRepo) Update(_ context.Context, _ *domain.Experiment) error { return nil }
func (m *mockDecideExpRepo) SaveVersion(_ context.Context, _ string, _ int, _ interface{}, _ string) error {
	return nil
}

func (m *mockDecideExpRepo) GetRunningByFlagKeys(_ context.Context, _ []string) ([]domain.Experiment, error) {
	return m.experiments, nil
}

func (m *mockDecideExpRepo) SetGuardrailRollback(_ context.Context, _ string, _ bool) error {
	return nil
}

func (m *mockDecideExpRepo) HasRunningOrPausedOnFlag(_ context.Context, _, _ string) (bool, error) {
	return false, nil
}

type mockDecideDecisionRepo struct {
	saved []*domain.DecisionRecord
}

func (m *mockDecideDecisionRepo) Save(_ context.Context, d *domain.DecisionRecord) error {
	m.saved = append(m.saved, d)
	return nil
}

func (m *mockDecideDecisionRepo) GetBySubjectAndFlag(_ context.Context, _, _ string, _ int) (*domain.DecisionRecord, error) {
	return nil, nil
}

func (m *mockDecideDecisionRepo) CountActiveBySubject(_ context.Context, _ string) (int, error) {
	return 0, nil
}

func (m *mockDecideDecisionRepo) GetLastParticipation(_ context.Context, _ string) (*domain.DecisionRecord, error) {
	return nil, nil
}

type mockConflictAuditRepo struct{}

func (m *mockConflictAuditRepo) Insert(_ context.Context, _ *domain.ConflictAuditEntry) error {
	return nil
}

func TestDecideHandler_FullFlow(t *testing.T) {
	gin.SetMode(gin.TestMode)
	flagRepo := &mockDecideFlagRepo{flags: map[string]domain.FeatureFlag{"feature_a": {Key: "feature_a", DefaultValue: "control"}}}
	expRepo := &mockDecideExpRepo{experiments: []domain.Experiment{}}
	decRepo := &mockDecideDecisionRepo{}
	uc := usecase.NewDecideUseCase(flagRepo, expRepo, decRepo, &mockConflictAuditRepo{}, domain.ParticipationPolicy{}, usecase.ConflictConfig{})
	h := NewDecideHandler(uc)
	r := gin.New()
	r.POST("/decide", h.Decide)

	reqBody := map[string]interface{}{
		"subject_id": "user-123",
		"flag_keys":  []string{"feature_a"},
		"attributes": map[string]interface{}{},
	}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/decide", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp struct {
		Decisions []usecase.Decision `json:"decisions"`
	}
	err := json.NewDecoder(w.Body).Decode(&resp)
	require.NoError(t, err)
	require.Len(t, resp.Decisions, 1)
	assert.Equal(t, "feature_a", resp.Decisions[0].FlagKey)
	assert.Equal(t, "control", resp.Decisions[0].Value)
	assert.Equal(t, "default", resp.Decisions[0].Reason)
	require.Len(t, decRepo.saved, 1)
	assert.Equal(t, "user-123", decRepo.saved[0].SubjectID)
	assert.Equal(t, "feature_a", decRepo.saved[0].FlagKey)
}

func TestDecideHandler_MissingSubjectID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	uc := usecase.NewDecideUseCase(&mockDecideFlagRepo{}, &mockDecideExpRepo{}, &mockDecideDecisionRepo{}, &mockConflictAuditRepo{}, domain.ParticipationPolicy{}, usecase.ConflictConfig{})
	h := NewDecideHandler(uc)
	r := gin.New()
	r.POST("/decide", h.Decide)

	body := `{"flag_keys":["feature_a"]}`
	req := httptest.NewRequest(http.MethodPost, "/decide", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestDecideHandler_MissingFlagKeys(t *testing.T) {
	gin.SetMode(gin.TestMode)
	uc := usecase.NewDecideUseCase(&mockDecideFlagRepo{}, &mockDecideExpRepo{}, &mockDecideDecisionRepo{}, &mockConflictAuditRepo{}, domain.ParticipationPolicy{}, usecase.ConflictConfig{})
	h := NewDecideHandler(uc)
	r := gin.New()
	r.POST("/decide", h.Decide)

	body := `{"subject_id":"u1"}`
	req := httptest.NewRequest(http.MethodPost, "/decide", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestDecideHandler_InvalidJSON(t *testing.T) {
	gin.SetMode(gin.TestMode)
	uc := usecase.NewDecideUseCase(&mockDecideFlagRepo{}, &mockDecideExpRepo{}, &mockDecideDecisionRepo{}, &mockConflictAuditRepo{}, domain.ParticipationPolicy{}, usecase.ConflictConfig{})
	h := NewDecideHandler(uc)
	r := gin.New()
	r.POST("/decide", h.Decide)

	req := httptest.NewRequest(http.MethodPost, "/decide", bytes.NewBufferString("not json"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}
