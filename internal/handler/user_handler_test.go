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

func TestUserHandler_Create(t *testing.T) {
	gin.SetMode(gin.TestMode)
	uc := usecase.NewUserUsecase(&mockUserRepoForHandler{})
	h := NewUserHandler(uc)

	body := `{"username":"alice","role":"experimenter"}`
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/users", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-Role", "admin")

	r := gin.New()
	r.Use(func(c *gin.Context) { c.Set("user_role", "admin"); c.Next() })
	r.POST("/users", h.Create)
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusCreated, w.Code)
	var u domain.User
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &u))
	assert.Equal(t, "alice", u.Username)
}

func TestUserHandler_List(t *testing.T) {
	gin.SetMode(gin.TestMode)
	uc := usecase.NewUserUsecase(&mockUserRepoForHandler{users: map[string]*domain.User{"u1": {ID: "u1", Username: "alice"}}})
	h := NewUserHandler(uc)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/users", nil)
	r := gin.New()
	r.GET("/users", h.List)
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var list []domain.User
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &list))
	assert.Len(t, list, 1)
}

type mockUserRepoForHandler struct {
	users map[string]*domain.User
}

func (m *mockUserRepoForHandler) Create(ctx context.Context, u *domain.User) error {
	u.ID = "gen-id"
	if m.users == nil {
		m.users = make(map[string]*domain.User)
	}
	m.users[u.ID] = u
	return nil
}

func (m *mockUserRepoForHandler) GetByID(ctx context.Context, id string) (*domain.User, error) {
	if m.users != nil {
		if u, ok := m.users[id]; ok {
			return u, nil
		}
	}
	return nil, domain.ErrNotFound
}

func (m *mockUserRepoForHandler) GetByUsername(ctx context.Context, name string) (*domain.User, error) {
	for _, u := range m.users {
		if u.Username == name {
			return u, nil
		}
	}
	return nil, nil
}

func (m *mockUserRepoForHandler) List(ctx context.Context) ([]domain.User, error) {
	if m.users == nil {
		return nil, nil
	}
	var out []domain.User
	for _, u := range m.users {
		out = append(out, *u)
	}
	return out, nil
}

func (m *mockUserRepoForHandler) UpdateRole(ctx context.Context, id string, r domain.Role) error {
	if m.users != nil {
		if _, ok := m.users[id]; !ok {
			return domain.ErrNotFound
		}
	}
	return nil
}

func TestUserHandler_GetByID_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	uc := usecase.NewUserUsecase(&mockUserRepoForHandler{users: map[string]*domain.User{"u1": {ID: "u1", Username: "alice", Role: domain.RoleExperimenter}}})
	h := NewUserHandler(uc)
	r := gin.New()
	r.GET("/users/:id", h.GetByID)

	req := httptest.NewRequest(http.MethodGet, "/users/u1", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var u domain.User
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &u))
	assert.Equal(t, "u1", u.ID)
	assert.Equal(t, "alice", u.Username)
}

func TestUserHandler_GetByID_NotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)
	uc := usecase.NewUserUsecase(&mockUserRepoForHandler{users: map[string]*domain.User{}})
	h := NewUserHandler(uc)
	r := gin.New()
	r.GET("/users/:id", h.GetByID)

	req := httptest.NewRequest(http.MethodGet, "/users/nonexistent", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestUserHandler_UpdateRole_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	uc := usecase.NewUserUsecase(&mockUserRepoForHandler{users: map[string]*domain.User{"u1": {ID: "u1", Username: "alice"}}})
	h := NewUserHandler(uc)
	r := gin.New()
	r.Use(func(c *gin.Context) { c.Set("user_role", "admin"); c.Next() })
	r.PATCH("/users/:id/role", h.UpdateRole)

	body := `{"role":"approver"}`
	req := httptest.NewRequest(http.MethodPatch, "/users/u1/role", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestUserHandler_UpdateRole_NotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)
	uc := usecase.NewUserUsecase(&mockUserRepoForHandler{users: map[string]*domain.User{}})
	h := NewUserHandler(uc)
	r := gin.New()
	r.Use(func(c *gin.Context) { c.Set("user_role", "admin"); c.Next() })
	r.PATCH("/users/:id/role", h.UpdateRole)

	body := `{"role":"approver"}`
	req := httptest.NewRequest(http.MethodPatch, "/users/nonexistent/role", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}
