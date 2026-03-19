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
	"github.com/lotty-org/lotty/internal/repository"
	"github.com/lotty-org/lotty/internal/usecase"
)

type mockLearningExpRepo struct {
	experiments map[string]*domain.Experiment
}

func (m *mockLearningExpRepo) Create(ctx context.Context, e *domain.Experiment) error { return nil }
func (m *mockLearningExpRepo) GetByID(ctx context.Context, id string) (*domain.Experiment, error) {
	if m.experiments != nil {
		if exp, ok := m.experiments[id]; ok {
			return exp, nil
		}
	}
	return nil, domain.ErrNotFound
}
func (m *mockLearningExpRepo) List(ctx context.Context) ([]domain.Experiment, error) { return nil, nil }
func (m *mockLearningExpRepo) Update(ctx context.Context, e *domain.Experiment) error {
	return nil
}

func (m *mockLearningExpRepo) SaveVersion(ctx context.Context, expID string, v int, s interface{}, by string) error {
	return nil
}

func (m *mockLearningExpRepo) GetRunningByFlagKeys(ctx context.Context, keys []string) ([]domain.Experiment, error) {
	return nil, nil
}

func (m *mockLearningExpRepo) SetGuardrailRollback(ctx context.Context, expID string, rb bool) error {
	return nil
}

func (m *mockLearningExpRepo) HasRunningOrPausedOnFlag(ctx context.Context, flagKey, excludeID string) (bool, error) {
	return false, nil
}

type mockLearningRepo struct {
	learnings     map[string]*domain.Learning
	byExp         map[string]*domain.Learning
	searchResult  []domain.Learning
	similarResult []domain.SimilarLearningMatch
}

func (m *mockLearningRepo) Create(ctx context.Context, l *domain.Learning) error {
	l.ID = "learning-" + l.ExperimentID
	if m.learnings == nil {
		m.learnings = make(map[string]*domain.Learning)
	}
	if m.byExp == nil {
		m.byExp = make(map[string]*domain.Learning)
	}
	cp := *l
	m.learnings[l.ID] = &cp
	m.byExp[l.ExperimentID] = &cp
	return nil
}

func (m *mockLearningRepo) GetByID(ctx context.Context, id string) (*domain.Learning, error) {
	if m.learnings != nil {
		if l, ok := m.learnings[id]; ok {
			return l, nil
		}
	}
	return nil, domain.ErrNotFound
}

func (m *mockLearningRepo) GetByExperimentID(ctx context.Context, experimentID string) (*domain.Learning, error) {
	if m.byExp != nil {
		if l, ok := m.byExp[experimentID]; ok {
			return l, nil
		}
	}
	return nil, domain.ErrNotFound
}

func (m *mockLearningRepo) Update(ctx context.Context, l *domain.Learning) error {
	if m.learnings != nil {
		m.learnings[l.ID] = l
	}
	return nil
}

func (m *mockLearningRepo) Search(ctx context.Context, filter domain.LearningFilter) ([]domain.Learning, error) {
	return m.searchResult, nil
}

func (m *mockLearningRepo) Delete(ctx context.Context, id string) error {
	if m.learnings != nil {
		if l, ok := m.learnings[id]; ok {
			delete(m.learnings, id)
			if m.byExp != nil && l != nil {
				delete(m.byExp, l.ExperimentID)
			}
			return nil
		}
	}
	return domain.ErrNotFound
}

func (m *mockLearningRepo) FindSimilar(ctx context.Context, experimentID string, limit int) ([]domain.SimilarLearningMatch, error) {
	return m.similarResult, nil
}

type mockLearningAuditRepo struct{}

func (m *mockLearningAuditRepo) Create(ctx context.Context, e *domain.AuditEntry) error {
	return nil
}

func (m *mockLearningAuditRepo) ListByEntity(ctx context.Context, entityType, entityID string) ([]domain.AuditEntry, error) {
	return nil, nil
}

var _ repository.ExperimentRepository = (*mockLearningExpRepo)(nil)

func TestCreateLearning_Success(t *testing.T) {
	expRepo := &mockLearningExpRepo{experiments: map[string]*domain.Experiment{
		"exp-1": {ID: "exp-1", Name: "Test Exp", FlagKey: "f1", Status: domain.StatusCompleted},
	}}
	learningRepo := &mockLearningRepo{}
	uc := usecase.NewLearningUsecase(learningRepo, expRepo, &mockLearningAuditRepo{})
	h := NewLearningHandler(uc)
	r := gin.New()
	r.Use(func(c *gin.Context) { c.Set("user_id", "u1"); c.Set("user_role", "experimenter"); c.Next() })
	r.POST("/learnings", h.Create)

	body := `{"experiment_id":"exp-1","hypothesis":"H","primary_metric":"m","result":"rollout","result_comment":"ok","notes":"n"}`
	req := httptest.NewRequest(http.MethodPost, "/learnings", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusCreated, w.Code)
	var resp struct {
		Data domain.Learning `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "exp-1", resp.Data.ExperimentID)
}

func TestCreateLearning_InvalidJSON(t *testing.T) {
	expRepo := &mockLearningExpRepo{experiments: map[string]*domain.Experiment{"exp-1": {ID: "exp-1", Status: domain.StatusCompleted}}}
	uc := usecase.NewLearningUsecase(&mockLearningRepo{}, expRepo, &mockLearningAuditRepo{})
	h := NewLearningHandler(uc)
	r := gin.New()
	r.Use(func(c *gin.Context) { c.Set("user_id", "u1"); c.Set("user_role", "experimenter"); c.Next() })
	r.POST("/learnings", h.Create)

	req := httptest.NewRequest(http.MethodPost, "/learnings", bytes.NewBufferString("not json"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestGetLearning_Success(t *testing.T) {
	learningRepo := &mockLearningRepo{
		learnings: map[string]*domain.Learning{
			"l1": {ID: "l1", ExperimentID: "exp-1", Hypothesis: "H", PrimaryMetric: "m", Result: domain.LearningResultRollout, ResultComment: "c", Notes: "n"},
		},
		byExp: map[string]*domain.Learning{"exp-1": {ID: "l1"}},
	}
	uc := usecase.NewLearningUsecase(learningRepo, &mockLearningExpRepo{}, &mockLearningAuditRepo{})
	h := NewLearningHandler(uc)
	r := gin.New()
	r.GET("/learnings/:id", h.GetByID)

	req := httptest.NewRequest(http.MethodGet, "/learnings/l1", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var resp struct {
		Data domain.Learning `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "l1", resp.Data.ID)
}

func TestGetLearning_NotFound(t *testing.T) {
	uc := usecase.NewLearningUsecase(&mockLearningRepo{learnings: map[string]*domain.Learning{}}, &mockLearningExpRepo{}, &mockLearningAuditRepo{})
	h := NewLearningHandler(uc)
	r := gin.New()
	r.GET("/learnings/:id", h.GetByID)

	req := httptest.NewRequest(http.MethodGet, "/learnings/nonexistent", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestUpdateLearning_Success(t *testing.T) {
	learningRepo := &mockLearningRepo{
		learnings: map[string]*domain.Learning{
			"l1": {ID: "l1", ExperimentID: "exp-1", CreatedBy: "user-1", Hypothesis: "H", PrimaryMetric: "m", Result: domain.LearningResultRollout, ResultComment: "c", Notes: "n"},
		},
		byExp: map[string]*domain.Learning{"exp-1": {ID: "l1"}},
	}
	uc := usecase.NewLearningUsecase(learningRepo, &mockLearningExpRepo{}, &mockLearningAuditRepo{})
	h := NewLearningHandler(uc)
	r := gin.New()
	r.Use(func(c *gin.Context) { c.Set("user_id", "user-1"); c.Set("user_role", "experimenter"); c.Next() })
	r.PUT("/learnings/:id", h.Update)

	body := `{"hypothesis":"H2","primary_metric":"m","result":"rollout","result_comment":"c2","notes":"n2"}`
	req := httptest.NewRequest(http.MethodPut, "/learnings/l1", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
}

func TestDeleteLearning_Success(t *testing.T) {
	learningRepo := &mockLearningRepo{
		learnings: map[string]*domain.Learning{
			"l1": {ID: "l1", ExperimentID: "exp-1"},
		},
		byExp: map[string]*domain.Learning{"exp-1": {ID: "l1"}},
	}
	uc := usecase.NewLearningUsecase(learningRepo, &mockLearningExpRepo{}, &mockLearningAuditRepo{})
	h := NewLearningHandler(uc)
	r := gin.New()
	r.DELETE("/learnings/:id", h.DeleteLearning)

	req := httptest.NewRequest(http.MethodDelete, "/learnings/l1", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)
}

func TestDeleteLearning_NotFound(t *testing.T) {
	uc := usecase.NewLearningUsecase(&mockLearningRepo{learnings: map[string]*domain.Learning{}}, &mockLearningExpRepo{}, &mockLearningAuditRepo{})
	h := NewLearningHandler(uc)
	r := gin.New()
	r.DELETE("/learnings/:id", h.DeleteLearning)

	req := httptest.NewRequest(http.MethodDelete, "/learnings/nonexistent", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestSearchLearnings_Success(t *testing.T) {
	learningRepo := &mockLearningRepo{
		searchResult: []domain.Learning{{ID: "l1", Hypothesis: "H1"}},
	}
	uc := usecase.NewLearningUsecase(learningRepo, &mockLearningExpRepo{}, &mockLearningAuditRepo{})
	h := NewLearningHandler(uc)
	r := gin.New()
	r.GET("/learnings/search", h.Search)

	req := httptest.NewRequest(http.MethodGet, "/learnings/search?q=test", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var resp struct {
		Data []domain.Learning `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Len(t, resp.Data, 1)
}

func TestFindSimilar_Success(t *testing.T) {
	learningRepo := &mockLearningRepo{
		similarResult: []domain.SimilarLearningMatch{
			{Learning: domain.Learning{ID: "l2"}, MatchScore: 2.0, MatchReasons: []string{"same flag"}},
		},
	}
	expRepo := &mockLearningExpRepo{experiments: map[string]*domain.Experiment{"exp-1": {ID: "exp-1"}}}
	uc := usecase.NewLearningUsecase(learningRepo, expRepo, &mockLearningAuditRepo{})
	h := NewLearningHandler(uc)
	r := gin.New()
	r.GET("/learnings/similar/:experiment_id", h.FindSimilar)

	req := httptest.NewRequest(http.MethodGet, "/learnings/similar/exp-1", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var resp struct {
		Data []domain.SimilarLearningMatch `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Len(t, resp.Data, 1)
}

func TestGetByExperimentID_Success(t *testing.T) {
	learningRepo := &mockLearningRepo{
		byExp: map[string]*domain.Learning{"exp-1": {ID: "l1", ExperimentID: "exp-1", Hypothesis: "H"}},
	}
	uc := usecase.NewLearningUsecase(learningRepo, &mockLearningExpRepo{}, &mockLearningAuditRepo{})
	h := NewLearningHandler(uc)
	r := gin.New()
	r.GET("/learnings/by-experiment/:experiment_id", h.GetByExperimentID)

	req := httptest.NewRequest(http.MethodGet, "/learnings/by-experiment/exp-1", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var resp struct {
		Data domain.Learning `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "exp-1", resp.Data.ExperimentID)
}
