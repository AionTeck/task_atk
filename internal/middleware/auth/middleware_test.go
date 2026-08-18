package auth

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"task_atk/internal/domain"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type mockAuthService struct {
	mock.Mock
}

func (m *mockAuthService) Register(dto domain.RegisterDTO) (string, error) {
	args := m.Called(dto)
	return args.String(0), args.Error(1)
}

func (m *mockAuthService) Login(dto domain.LoginDTO) (string, error) {
	args := m.Called(dto)
	return args.String(0), args.Error(1)
}

func (m *mockAuthService) ValidateToken(tokenString string) (int, error) {
	args := m.Called(tokenString)
	return args.Int(0), args.Error(1)
}

func newProtectedEngine(svc domain.AuthService) (engine *gin.Engine, calledDownstream *bool) {
	gin.SetMode(gin.TestMode)

	called := false
	engine = gin.New()
	engine.Use(AuthMiddleware(svc))
	engine.GET("/protected", func(c *gin.Context) {
		called = true
		c.JSON(http.StatusOK, gin.H{"user_id": c.MustGet(UserIDKey)})
	})

	return engine, &called
}

func TestAuthMiddleware(t *testing.T) {
	t.Run("missing header", func(t *testing.T) {
		mockSvc := new(mockAuthService)
		engine, called := newProtectedEngine(mockSvc)

		req := httptest.NewRequest(http.MethodGet, "/protected", nil)
		w := httptest.NewRecorder()

		engine.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
		assert.False(t, *called, "downstream handler should not run without a token")
		mockSvc.AssertNotCalled(t, "ValidateToken", mock.Anything)
	})

	t.Run("header without Bearer prefix", func(t *testing.T) {
		mockSvc := new(mockAuthService)
		engine, called := newProtectedEngine(mockSvc)

		req := httptest.NewRequest(http.MethodGet, "/protected", nil)
		req.Header.Set("Authorization", "some-raw-token")
		w := httptest.NewRecorder()

		engine.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
		assert.False(t, *called)
		mockSvc.AssertNotCalled(t, "ValidateToken", mock.Anything)
	})

	t.Run("invalid token", func(t *testing.T) {
		mockSvc := new(mockAuthService)
		mockSvc.On("ValidateToken", "bad-token").Return(0, errors.New("invalid token"))
		engine, called := newProtectedEngine(mockSvc)

		req := httptest.NewRequest(http.MethodGet, "/protected", nil)
		req.Header.Set("Authorization", "Bearer bad-token")
		w := httptest.NewRecorder()

		engine.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
		assert.False(t, *called, "downstream handler should not run when token validation fails")
		mockSvc.AssertExpectations(t)
	})

	t.Run("valid token", func(t *testing.T) {
		mockSvc := new(mockAuthService)
		mockSvc.On("ValidateToken", "good-token").Return(42, nil)
		engine, called := newProtectedEngine(mockSvc)

		req := httptest.NewRequest(http.MethodGet, "/protected", nil)
		req.Header.Set("Authorization", "Bearer good-token")
		w := httptest.NewRecorder()

		engine.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.True(t, *called)
		assert.JSONEq(t, `{"user_id":42}`, w.Body.String())
		mockSvc.AssertExpectations(t)
	})
}
