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

func TestExperimentHandler_Create(t *testing.T) {
	gin.SetMode(gin.TestMode)
	flagRepo := &mockExpFlagRepo{flags: map[string]domain.FeatureFlag{"f1": {Key: "f1", ValueType: domain.ValueTypeString, DefaultValue: "v"}}}
	expRepo := &mockExpExperimentRepo{experiments: map[string]*domain.Experiment{}}
	expUC := usecase.NewExperimentUsecase(expRepo, flagRepo)
	lifecycleUC := usecase.NewExperimentLifecycleUseCase(expRepo, &mockExpReviewRepo{}, &mockExpApproverRepo{}, &mockExpUserRepo{}, &mockExpAuditRepo{})
	h := NewExperimentHandler(expUC, lifecycleUC)

	body := `{"name":"Test","flag_key":"f1","owner_id":"u1","audience_percentage":100,"variants":[{"key":"c","value":"v","weight":100,"is_control":true}]}`
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/experiments", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-Role", "experimenter")

	r := gin.New()
	r.Use(func(c *gin.Context) { c.Set("user_role", "experimenter"); c.Next() })
	r.POST("/experiments", h.Create)
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusCreated, w.Code)
	var exp domain.Experiment
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &exp))
	assert.Equal(t, "Test", exp.Name)
	assert.Equal(t, domain.StatusDraft, exp.Status)
}

func TestExperimentHandler_List(t *testing.T) {
	gin.SetMode(gin.TestMode)
	expRepo := &mockExpExperimentRepo{experiments: map[string]*domain.Experiment{}}
	expUC := usecase.NewExperimentUsecase(expRepo, &mockExpFlagRepo{})
	h := NewExperimentHandler(expUC, nil)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/experiments", nil)
	r := gin.New()
	r.GET("/experiments", h.List)
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
}

func TestExperimentHandler_GetByID_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	exp := &domain.Experiment{ID: "exp-1", Name: "Test", FlagKey: "f1", Status: domain.StatusDraft}
	expRepo := &mockExpExperimentRepo{experiments: map[string]*domain.Experiment{"exp-1": exp}}
	expUC := usecase.NewExperimentUsecase(expRepo, &mockExpFlagRepo{})
	h := NewExperimentHandler(expUC, nil)
	r := gin.New()
	r.GET("/experiments/:id", h.GetByID)

	req := httptest.NewRequest(http.MethodGet, "/experiments/exp-1", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var resp domain.Experiment
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "exp-1", resp.ID)
	assert.Equal(t, "Test", resp.Name)
}

func TestExperimentHandler_GetByID_NotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)
	expRepo := &mockExpExperimentRepo{experiments: map[string]*domain.Experiment{}}
	expUC := usecase.NewExperimentUsecase(expRepo, &mockExpFlagRepo{})
	h := NewExperimentHandler(expUC, nil)
	r := gin.New()
	r.GET("/experiments/:id", h.GetByID)

	req := httptest.NewRequest(http.MethodGet, "/experiments/nonexistent", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

type mockExpFlagRepo struct {
	flags map[string]domain.FeatureFlag
}

func (m *mockExpFlagRepo) Create(ctx context.Context, f *domain.FeatureFlag) error { return nil }

func (m *mockExpFlagRepo) GetByKey(ctx context.Context, key string) (*domain.FeatureFlag, error) {
	if m.flags != nil {
		if f, ok := m.flags[key]; ok {
			return &f, nil
		}
	}
	return nil, nil
}

func (m *mockExpFlagRepo) GetByKeys(ctx context.Context, keys []string) ([]domain.FeatureFlag, error) {
	return nil, nil
}

func (m *mockExpFlagRepo) List(ctx context.Context) ([]domain.FeatureFlag, error) { return nil, nil }

func (m *mockExpFlagRepo) UpdateDefault(ctx context.Context, key string, v interface{}) error {
	return nil
}
func (m *mockExpFlagRepo) Update(ctx context.Context, f *domain.FeatureFlag) error { return nil }
func (m *mockExpFlagRepo) Delete(ctx context.Context, key string) error            { return nil }

type mockExpExperimentRepo struct {
	experiments map[string]*domain.Experiment
}

func (m *mockExpExperimentRepo) Create(ctx context.Context, e *domain.Experiment) error {
	if m.experiments != nil {
		m.experiments[e.ID] = e
	}
	return nil
}

func (m *mockExpExperimentRepo) GetByID(ctx context.Context, id string) (*domain.Experiment, error) {
	if m.experiments != nil {
		if exp, ok := m.experiments[id]; ok {
			return exp, nil
		}
	}
	return nil, domain.ErrNotFound
}

func (m *mockExpExperimentRepo) List(ctx context.Context) ([]domain.Experiment, error) {
	return nil, nil
}

func (m *mockExpExperimentRepo) Update(ctx context.Context, e *domain.Experiment) error { return nil }

func (m *mockExpExperimentRepo) SaveVersion(ctx context.Context, expID string, v int, s interface{}, by string) error {
	return nil
}

func (m *mockExpExperimentRepo) GetRunningByFlagKeys(ctx context.Context, keys []string) ([]domain.Experiment, error) {
	return nil, nil
}

func (m *mockExpExperimentRepo) SetGuardrailRollback(ctx context.Context, expID string, rb bool) error {
	return nil
}

func (m *mockExpExperimentRepo) HasRunningOrPausedOnFlag(ctx context.Context, flagKey, excludeID string) (bool, error) {
	return false, nil
}

type mockExpReviewRepo struct {
	approvedCount map[string]int
}

func (m *mockExpReviewRepo) Create(ctx context.Context, r *domain.Review) error { return nil }

func (m *mockExpReviewRepo) ListByExperiment(ctx context.Context, id string) ([]domain.Review, error) {
	return nil, nil
}

func (m *mockExpReviewRepo) CountApprovedByExperiment(ctx context.Context, id string) (int, error) {
	if m.approvedCount != nil {
		return m.approvedCount[id], nil
	}
	return 0, nil
}

func (m *mockExpReviewRepo) DeleteByExperiment(ctx context.Context, id string) error { return nil }

type mockExpApproverRepo struct {
	group map[string]*domain.ApproverGroup
}

func (m *mockExpApproverRepo) GetByExperimenterID(ctx context.Context, id string) (*domain.ApproverGroup, error) {
	if m.group != nil {
		return m.group[id], nil
	}
	return nil, nil
}

func (m *mockExpApproverRepo) Create(ctx context.Context, g *domain.ApproverGroup) error { return nil }

func (m *mockExpApproverRepo) Update(ctx context.Context, g *domain.ApproverGroup) error { return nil }

func (m *mockExpApproverRepo) SetMembers(ctx context.Context, gid string, ids []string) error {
	return nil
}

type mockExpUserRepo struct {
	users map[string]*domain.User
}

func (m *mockExpUserRepo) Create(ctx context.Context, u *domain.User) error { return nil }

func (m *mockExpUserRepo) GetByID(ctx context.Context, id string) (*domain.User, error) {
	if m.users != nil {
		return m.users[id], nil
	}
	return nil, nil
}

func (m *mockExpUserRepo) GetByUsername(ctx context.Context, name string) (*domain.User, error) {
	return nil, nil
}

func (m *mockExpUserRepo) List(ctx context.Context) ([]domain.User, error) { return nil, nil }

func (m *mockExpUserRepo) UpdateRole(ctx context.Context, id string, r domain.Role) error {
	return nil
}

type mockExpAuditRepo struct{}

func (m *mockExpAuditRepo) Create(ctx context.Context, e *domain.AuditEntry) error { return nil }

func (m *mockExpAuditRepo) ListByEntity(ctx context.Context, entityType, entityID string) ([]domain.AuditEntry, error) {
	return nil, nil
}

func TestSubmitForReview_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	exp := &domain.Experiment{
		ID: "exp-1", FlagKey: "fl", Status: domain.StatusDraft, OwnerID: "owner-1",
		AudiencePercentage: 100,
		Variants:           []domain.Variant{{ID: "v1", Key: "c", Value: "v", Weight: 100, IsControl: true}},
	}
	expRepo := &mockExpExperimentRepo{experiments: map[string]*domain.Experiment{"exp-1": exp}}
	lifecycleUC := usecase.NewExperimentLifecycleUseCase(expRepo, &mockExpReviewRepo{}, &mockExpApproverRepo{}, &mockExpUserRepo{}, &mockExpAuditRepo{})
	expUC := usecase.NewExperimentUsecase(expRepo, &mockExpFlagRepo{})
	h := NewExperimentHandler(expUC, lifecycleUC)
	r := gin.New()
	r.Use(func(c *gin.Context) { c.Set("user_id", "owner-1"); c.Set("user_role", "experimenter"); c.Next() })
	r.POST("/experiments/:id/submit-review", h.SubmitForReview)
	r.GET("/experiments/:id", h.GetByID)

	req := httptest.NewRequest(http.MethodPost, "/experiments/exp-1/submit-review", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, domain.StatusInReview, exp.Status)
}

func TestSubmitForReview_NotOwner(t *testing.T) {
	gin.SetMode(gin.TestMode)
	exp := &domain.Experiment{
		ID: "exp-1", FlagKey: "fl", Status: domain.StatusDraft, OwnerID: "owner-1",
		AudiencePercentage: 100,
		Variants:           []domain.Variant{{ID: "v1", Key: "c", Value: "v", Weight: 100, IsControl: true}},
	}
	expRepo := &mockExpExperimentRepo{experiments: map[string]*domain.Experiment{"exp-1": exp}}
	userRepo := &mockExpUserRepo{users: map[string]*domain.User{"other": {ID: "other", Role: domain.RoleViewer}}}
	lifecycleUC := usecase.NewExperimentLifecycleUseCase(expRepo, &mockExpReviewRepo{}, &mockExpApproverRepo{}, userRepo, &mockExpAuditRepo{})
	expUC := usecase.NewExperimentUsecase(expRepo, &mockExpFlagRepo{})
	h := NewExperimentHandler(expUC, lifecycleUC)
	r := gin.New()
	r.Use(func(c *gin.Context) { c.Set("user_id", "other"); c.Set("user_role", "viewer"); c.Next() })
	r.POST("/experiments/:id/submit-review", h.SubmitForReview)

	req := httptest.NewRequest(http.MethodPost, "/experiments/exp-1/submit-review", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusForbidden, w.Code)
}

func TestReview_Approve_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	exp := &domain.Experiment{ID: "exp-1", FlagKey: "fl", Status: domain.StatusInReview, OwnerID: "owner-1"}
	expRepo := &mockExpExperimentRepo{experiments: map[string]*domain.Experiment{"exp-1": exp}}
	reviewRepo := &mockExpReviewRepo{approvedCount: map[string]int{"exp-1": 1}}
	approverRepo := &mockExpApproverRepo{group: map[string]*domain.ApproverGroup{"owner-1": {MinApprovals: 1, ApproverIDs: []string{"apr-1"}}}}
	lifecycleUC := usecase.NewExperimentLifecycleUseCase(expRepo, reviewRepo, approverRepo, &mockExpUserRepo{}, &mockExpAuditRepo{})
	expUC := usecase.NewExperimentUsecase(expRepo, &mockExpFlagRepo{})
	h := NewExperimentHandler(expUC, lifecycleUC)
	r := gin.New()
	r.Use(func(c *gin.Context) { c.Set("user_id", "apr-1"); c.Set("user_role", "approver"); c.Next() })
	r.POST("/experiments/:id/review", h.Review)

	body := `{"decision":"approved","comment":"looks good"}`
	req := httptest.NewRequest(http.MethodPost, "/experiments/exp-1/review", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, domain.StatusApproved, exp.Status)
}

func TestReview_Reject_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	exp := &domain.Experiment{ID: "exp-1", FlagKey: "fl", Status: domain.StatusInReview, OwnerID: "owner-1"}
	expRepo := &mockExpExperimentRepo{experiments: map[string]*domain.Experiment{"exp-1": exp}}
	approverRepo := &mockExpApproverRepo{group: map[string]*domain.ApproverGroup{"owner-1": {MinApprovals: 1, ApproverIDs: []string{"apr-1"}}}}
	lifecycleUC := usecase.NewExperimentLifecycleUseCase(expRepo, &mockExpReviewRepo{}, approverRepo, &mockExpUserRepo{}, &mockExpAuditRepo{})
	expUC := usecase.NewExperimentUsecase(expRepo, &mockExpFlagRepo{})
	h := NewExperimentHandler(expUC, lifecycleUC)
	r := gin.New()
	r.Use(func(c *gin.Context) { c.Set("user_id", "apr-1"); c.Set("user_role", "approver"); c.Next() })
	r.POST("/experiments/:id/review", h.Review)

	body := `{"decision":"rejected","comment":"needs work"}`
	req := httptest.NewRequest(http.MethodPost, "/experiments/exp-1/review", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, domain.StatusRejected, exp.Status)
}

func TestReview_SelfReview(t *testing.T) {
	gin.SetMode(gin.TestMode)
	exp := &domain.Experiment{ID: "exp-1", FlagKey: "fl", Status: domain.StatusInReview, OwnerID: "owner-1"}
	expRepo := &mockExpExperimentRepo{experiments: map[string]*domain.Experiment{"exp-1": exp}}
	lifecycleUC := usecase.NewExperimentLifecycleUseCase(expRepo, &mockExpReviewRepo{}, &mockExpApproverRepo{}, &mockExpUserRepo{}, &mockExpAuditRepo{})
	expUC := usecase.NewExperimentUsecase(expRepo, &mockExpFlagRepo{})
	h := NewExperimentHandler(expUC, lifecycleUC)
	r := gin.New()
	r.Use(func(c *gin.Context) { c.Set("user_id", "owner-1"); c.Set("user_role", "experimenter"); c.Next() })
	r.POST("/experiments/:id/review", h.Review)

	body := `{"decision":"approved","comment":"my own"}`
	req := httptest.NewRequest(http.MethodPost, "/experiments/exp-1/review", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestReview_InvalidDecision(t *testing.T) {
	gin.SetMode(gin.TestMode)
	exp := &domain.Experiment{ID: "exp-1", FlagKey: "fl", Status: domain.StatusInReview, OwnerID: "owner-1"}
	expRepo := &mockExpExperimentRepo{experiments: map[string]*domain.Experiment{"exp-1": exp}}
	lifecycleUC := usecase.NewExperimentLifecycleUseCase(expRepo, &mockExpReviewRepo{}, &mockExpApproverRepo{}, &mockExpUserRepo{}, &mockExpAuditRepo{})
	expUC := usecase.NewExperimentUsecase(expRepo, &mockExpFlagRepo{})
	h := NewExperimentHandler(expUC, lifecycleUC)
	r := gin.New()
	r.Use(func(c *gin.Context) { c.Set("user_id", "apr-1"); c.Set("user_role", "approver"); c.Next() })
	r.POST("/experiments/:id/review", h.Review)

	body := `{"decision":"invalid","comment":"x"}`
	req := httptest.NewRequest(http.MethodPost, "/experiments/exp-1/review", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestReview_NoComment(t *testing.T) {
	gin.SetMode(gin.TestMode)
	exp := &domain.Experiment{ID: "exp-1", FlagKey: "fl", Status: domain.StatusInReview, OwnerID: "owner-1"}
	expRepo := &mockExpExperimentRepo{experiments: map[string]*domain.Experiment{"exp-1": exp}}
	reviewRepo := &mockExpReviewRepo{approvedCount: map[string]int{"exp-1": 1}}
	approverRepo := &mockExpApproverRepo{group: map[string]*domain.ApproverGroup{"owner-1": {MinApprovals: 1, ApproverIDs: []string{"apr-1"}}}}
	lifecycleUC := usecase.NewExperimentLifecycleUseCase(expRepo, reviewRepo, approverRepo, &mockExpUserRepo{}, &mockExpAuditRepo{})
	expUC := usecase.NewExperimentUsecase(expRepo, &mockExpFlagRepo{})
	h := NewExperimentHandler(expUC, lifecycleUC)
	r := gin.New()
	r.Use(func(c *gin.Context) { c.Set("user_id", "apr-1"); c.Set("user_role", "approver"); c.Next() })
	r.POST("/experiments/:id/review", h.Review)

	body := `{"decision":"approved"}`
	req := httptest.NewRequest(http.MethodPost, "/experiments/exp-1/review", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
}
