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

type mockExpRepoForFlagHandler struct {
	hasRunning func(flagKey, excludeID string) bool
}

func (m *mockExpRepoForFlagHandler) Create(ctx context.Context, exp *domain.Experiment) error {
	return nil
}

func (m *mockExpRepoForFlagHandler) GetByID(ctx context.Context, id string) (*domain.Experiment, error) {
	return nil, nil
}

func (m *mockExpRepoForFlagHandler) List(ctx context.Context) ([]domain.Experiment, error) {
	return nil, nil
}

func (m *mockExpRepoForFlagHandler) Update(ctx context.Context, exp *domain.Experiment) error {
	return nil
}

func (m *mockExpRepoForFlagHandler) SaveVersion(ctx context.Context, expID string, v int, s interface{}, by string) error {
	return nil
}

func (m *mockExpRepoForFlagHandler) GetRunningByFlagKeys(ctx context.Context, keys []string) ([]domain.Experiment, error) {
	return nil, nil
}

func (m *mockExpRepoForFlagHandler) SetGuardrailRollback(ctx context.Context, expID string, rb bool) error {
	return nil
}

func (m *mockExpRepoForFlagHandler) HasRunningOrPausedOnFlag(ctx context.Context, flagKey, excludeID string) (bool, error) {
	if m.hasRunning != nil {
		return m.hasRunning(flagKey, excludeID), nil
	}
	return false, nil
}

var _ repository.ExperimentRepository = (*mockExpRepoForFlagHandler)(nil)

func TestFlagHandler_Create(t *testing.T) {
	gin.SetMode(gin.TestMode)
	uc := usecase.NewFlagUsecase(&mockFlagRepoForHandler{flags: map[string]domain.FeatureFlag{}}, &mockExpRepoForFlagHandler{})
	h := NewFlagHandler(uc)

	body := `{"key":"f1","value_type":"string","default_value":"v"}`
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/flags", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")

	r := gin.New()
	r.POST("/flags", h.Create)
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusCreated, w.Code)
	var flag domain.FeatureFlag
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &flag))
	assert.Equal(t, "f1", flag.Key)
}

func TestFlagHandler_List(t *testing.T) {
	gin.SetMode(gin.TestMode)
	uc := usecase.NewFlagUsecase(&mockFlagRepoForHandler{flags: map[string]domain.FeatureFlag{"f1": {Key: "f1"}}}, &mockExpRepoForFlagHandler{})
	h := NewFlagHandler(uc)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/flags", nil)
	r := gin.New()
	r.GET("/flags", h.List)
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var list []domain.FeatureFlag
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &list))
	assert.Len(t, list, 1)
}

type mockFlagRepoForHandler struct {
	flags            map[string]domain.FeatureFlag
	createUniqueViol bool
}

func (m *mockFlagRepoForHandler) Create(ctx context.Context, flag *domain.FeatureFlag) error {
	if m.createUniqueViol {
		return domain.ErrAlreadyExists
	}
	if m.flags == nil {
		m.flags = make(map[string]domain.FeatureFlag)
	}
	m.flags[flag.Key] = *flag
	return nil
}

func (m *mockFlagRepoForHandler) GetByKey(ctx context.Context, key string) (*domain.FeatureFlag, error) {
	if m.flags != nil {
		if f, ok := m.flags[key]; ok {
			return &f, nil
		}
	}
	return nil, domain.ErrNotFound
}

func (m *mockFlagRepoForHandler) GetByKeys(ctx context.Context, keys []string) ([]domain.FeatureFlag, error) {
	var out []domain.FeatureFlag
	for _, k := range keys {
		if f, ok := m.flags[k]; ok {
			out = append(out, f)
		}
	}
	return out, nil
}

func (m *mockFlagRepoForHandler) List(ctx context.Context) ([]domain.FeatureFlag, error) {
	var out []domain.FeatureFlag
	for _, f := range m.flags {
		out = append(out, f)
	}
	return out, nil
}

func (m *mockFlagRepoForHandler) UpdateDefault(ctx context.Context, key string, val interface{}) error {
	return nil
}

func (m *mockFlagRepoForHandler) Update(ctx context.Context, flag *domain.FeatureFlag) error {
	if m.flags == nil {
		return domain.ErrNotFound
	}
	if _, ok := m.flags[flag.Key]; !ok {
		return domain.ErrNotFound
	}
	m.flags[flag.Key] = *flag
	return nil
}

func (m *mockFlagRepoForHandler) Delete(ctx context.Context, key string) error {
	if m.flags == nil {
		return domain.ErrNotFound
	}
	if _, ok := m.flags[key]; !ok {
		return domain.ErrNotFound
	}
	delete(m.flags, key)
	return nil
}

func TestCreateFlag_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	uc := usecase.NewFlagUsecase(&mockFlagRepoForHandler{flags: map[string]domain.FeatureFlag{}}, &mockExpRepoForFlagHandler{})
	h := NewFlagHandler(uc)
	r := gin.New()
	r.POST("/api/v1/flags", h.Create)

	body := `{"key":"new_flag","value_type":"string","default_value":"v"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/flags", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusCreated, w.Code)
	var resp domain.FeatureFlag
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "new_flag", resp.Key)
}

func TestCreateFlag_InvalidJSON(t *testing.T) {
	gin.SetMode(gin.TestMode)
	uc := usecase.NewFlagUsecase(&mockFlagRepoForHandler{}, &mockExpRepoForFlagHandler{})
	h := NewFlagHandler(uc)
	r := gin.New()
	r.POST("/api/v1/flags", h.Create)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/flags", bytes.NewBufferString("not json"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestCreateFlag_InvalidValueType(t *testing.T) {
	gin.SetMode(gin.TestMode)
	uc := usecase.NewFlagUsecase(&mockFlagRepoForHandler{}, &mockExpRepoForFlagHandler{})
	h := NewFlagHandler(uc)
	r := gin.New()
	r.POST("/api/v1/flags", h.Create)

	body := `{"key":"f1","value_type":"unknown","default_value":"v"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/flags", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestCreateFlag_DuplicateKey(t *testing.T) {
	gin.SetMode(gin.TestMode)
	uc := usecase.NewFlagUsecase(&mockFlagRepoForHandler{flags: map[string]domain.FeatureFlag{}, createUniqueViol: true}, &mockExpRepoForFlagHandler{})
	h := NewFlagHandler(uc)
	r := gin.New()
	r.POST("/api/v1/flags", h.Create)

	body := `{"key":"dup","value_type":"string","default_value":"v"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/flags", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusConflict, w.Code)
}

func TestGetFlag_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	f := domain.FeatureFlag{Key: "f1", ValueType: domain.ValueTypeString, DefaultValue: "v"}
	uc := usecase.NewFlagUsecase(&mockFlagRepoForHandler{flags: map[string]domain.FeatureFlag{"f1": f}}, &mockExpRepoForFlagHandler{})
	h := NewFlagHandler(uc)
	r := gin.New()
	r.GET("/api/v1/flags/:key", h.GetByKey)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/flags/f1", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var resp domain.FeatureFlag
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "f1", resp.Key)
}

func TestGetFlag_NotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)
	uc := usecase.NewFlagUsecase(&mockFlagRepoForHandler{flags: map[string]domain.FeatureFlag{}}, &mockExpRepoForFlagHandler{})
	h := NewFlagHandler(uc)
	r := gin.New()
	r.GET("/api/v1/flags/:key", h.GetByKey)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/flags/nonexistent", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestListFlags_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	uc := usecase.NewFlagUsecase(&mockFlagRepoForHandler{flags: map[string]domain.FeatureFlag{"f1": {Key: "f1"}, "f2": {Key: "f2"}}}, &mockExpRepoForFlagHandler{})
	h := NewFlagHandler(uc)
	r := gin.New()
	r.GET("/api/v1/flags", h.List)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/flags", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var list []domain.FeatureFlag
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &list))
	assert.Len(t, list, 2)
}

func TestUpdateFlag_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	f := domain.FeatureFlag{Key: "f1", ValueType: domain.ValueTypeString, DefaultValue: "old", Description: "old desc"}
	uc := usecase.NewFlagUsecase(&mockFlagRepoForHandler{flags: map[string]domain.FeatureFlag{"f1": f}}, &mockExpRepoForFlagHandler{})
	h := NewFlagHandler(uc)
	r := gin.New()
	r.PUT("/api/v1/flags/:key", h.UpdateFlag)

	body := `{"description":"new desc"}`
	req := httptest.NewRequest(http.MethodPut, "/api/v1/flags/f1", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var resp domain.FeatureFlag
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "new desc", resp.Description)
}

func TestUpdateFlag_NotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)
	uc := usecase.NewFlagUsecase(&mockFlagRepoForHandler{flags: map[string]domain.FeatureFlag{}}, &mockExpRepoForFlagHandler{})
	h := NewFlagHandler(uc)
	r := gin.New()
	r.PUT("/api/v1/flags/:key", h.UpdateFlag)

	body := `{"description":"new"}`
	req := httptest.NewRequest(http.MethodPut, "/api/v1/flags/nonexistent", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestUpdateDefault_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	f := domain.FeatureFlag{Key: "f1", ValueType: domain.ValueTypeString, DefaultValue: "old"}
	uc := usecase.NewFlagUsecase(&mockFlagRepoForHandler{flags: map[string]domain.FeatureFlag{"f1": f}}, &mockExpRepoForFlagHandler{})
	h := NewFlagHandler(uc)
	r := gin.New()
	r.PATCH("/api/v1/flags/:key/default", h.UpdateDefault)

	body := `{"default_value":"new_value"}`
	req := httptest.NewRequest(http.MethodPatch, "/api/v1/flags/f1/default", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestUpdateDefault_InvalidValue(t *testing.T) {
	gin.SetMode(gin.TestMode)
	f := domain.FeatureFlag{Key: "f1", ValueType: domain.ValueTypeInteger, DefaultValue: float64(10)}
	uc := usecase.NewFlagUsecase(&mockFlagRepoForHandler{flags: map[string]domain.FeatureFlag{"f1": f}}, &mockExpRepoForFlagHandler{})
	h := NewFlagHandler(uc)
	r := gin.New()
	r.PATCH("/api/v1/flags/:key/default", h.UpdateDefault)

	body := `{"default_value":3.14}`
	req := httptest.NewRequest(http.MethodPatch, "/api/v1/flags/f1/default", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestDeleteFlag_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	uc := usecase.NewFlagUsecase(&mockFlagRepoForHandler{flags: map[string]domain.FeatureFlag{"f1": {Key: "f1", ValueType: domain.ValueTypeString, DefaultValue: "v"}}}, &mockExpRepoForFlagHandler{})
	h := NewFlagHandler(uc)
	r := gin.New()
	r.DELETE("/api/v1/flags/:key", h.DeleteFlag)

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/flags/f1", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)
}

func TestDeleteFlag_NotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)
	uc := usecase.NewFlagUsecase(&mockFlagRepoForHandler{flags: map[string]domain.FeatureFlag{}}, &mockExpRepoForFlagHandler{})
	h := NewFlagHandler(uc)
	r := gin.New()
	r.DELETE("/api/v1/flags/:key", h.DeleteFlag)

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/flags/nonexistent", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestDeleteFlag_ActiveExperiment(t *testing.T) {
	gin.SetMode(gin.TestMode)
	expRepo := &mockExpRepoForFlagHandler{
		hasRunning: func(flagKey, excludeID string) bool { return flagKey == "f1" },
	}
	uc := usecase.NewFlagUsecase(&mockFlagRepoForHandler{flags: map[string]domain.FeatureFlag{"f1": {Key: "f1"}}}, expRepo)
	h := NewFlagHandler(uc)
	r := gin.New()
	r.DELETE("/api/v1/flags/:key", h.DeleteFlag)

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/flags/f1", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}
