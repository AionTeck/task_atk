package auth

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"task_atk/internal/domain"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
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

func newJSONRequest(method, target string, body any) *http.Request {
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(method, target, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	return req
}

func TestController_SignUp(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("success", func(t *testing.T) {
		mockSvc := new(mockAuthService)
		mockSvc.On("Register", domain.RegisterDTO{Email: "a@b.com", Password: "pass1234"}).
			Return("token-123", nil)

		c := &controller{service: mockSvc}

		w := httptest.NewRecorder()
		ctx, _ := gin.CreateTestContext(w)
		ctx.Request = newJSONRequest(http.MethodPost, "/auth/sign-up",
			domain.RegisterDTO{Email: "a@b.com", Password: "pass1234"})

		c.SignUp(ctx)

		assert.Equal(t, http.StatusOK, w.Code)

		var got map[string]string
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &got))
		assert.Equal(t, "token-123", got["token"])

		mockSvc.AssertExpectations(t)
	})

	t.Run("invalid body", func(t *testing.T) {
		mockSvc := new(mockAuthService)
		c := &controller{service: mockSvc}

		w := httptest.NewRecorder()
		ctx, _ := gin.CreateTestContext(w)
		// email пустой -> падает на binding:"required" еще до вызова сервиса.
		ctx.Request = newJSONRequest(http.MethodPost, "/auth/sign-up",
			domain.RegisterDTO{Email: "", Password: "pass1234"})

		c.SignUp(ctx)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Register", mock.Anything)
	})

	t.Run("service error", func(t *testing.T) {
		mockSvc := new(mockAuthService)
		mockSvc.On("Register", domain.RegisterDTO{Email: "dup@b.com", Password: "pass1234"}).
			Return("", errors.New("user with email dup@b.com already existed"))

		c := &controller{service: mockSvc}

		w := httptest.NewRecorder()
		ctx, _ := gin.CreateTestContext(w)
		ctx.Request = newJSONRequest(http.MethodPost, "/auth/sign-up",
			domain.RegisterDTO{Email: "dup@b.com", Password: "pass1234"})

		c.SignUp(ctx)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		mockSvc.AssertExpectations(t)
	})
}

func TestController_SignIn(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("success", func(t *testing.T) {
		mockSvc := new(mockAuthService)
		mockSvc.On("Login", domain.LoginDTO{Email: "a@b.com", Password: "pass1234"}).
			Return("token-456", nil)

		c := &controller{service: mockSvc}

		w := httptest.NewRecorder()
		ctx, _ := gin.CreateTestContext(w)
		ctx.Request = newJSONRequest(http.MethodPost, "/auth/sign-in",
			domain.LoginDTO{Email: "a@b.com", Password: "pass1234"})

		c.SignIn(ctx)

		assert.Equal(t, http.StatusOK, w.Code)

		var got map[string]string
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &got))
		assert.Equal(t, "token-456", got["token"])

		mockSvc.AssertExpectations(t)
	})

	t.Run("invalid body", func(t *testing.T) {
		mockSvc := new(mockAuthService)
		c := &controller{service: mockSvc}

		w := httptest.NewRecorder()
		ctx, _ := gin.CreateTestContext(w)
		ctx.Request = newJSONRequest(http.MethodPost, "/auth/sign-in",
			domain.LoginDTO{Email: "a@b.com", Password: ""})

		c.SignIn(ctx)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Login", mock.Anything)
	})

	t.Run("invalid credentials", func(t *testing.T) {
		mockSvc := new(mockAuthService)
		mockSvc.On("Login", domain.LoginDTO{Email: "a@b.com", Password: "wrong"}).
			Return("", errors.New("email or Password is invalid"))

		c := &controller{service: mockSvc}

		w := httptest.NewRecorder()
		ctx, _ := gin.CreateTestContext(w)
		ctx.Request = newJSONRequest(http.MethodPost, "/auth/sign-in",
			domain.LoginDTO{Email: "a@b.com", Password: "wrong"})

		c.SignIn(ctx)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
		mockSvc.AssertExpectations(t)
	})
}
