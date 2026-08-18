package service

import (
	"errors"
	"testing"
	"time"

	"task_atk/internal/domain"
	"task_atk/pkg/config"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

type mockUserRepository struct {
	mock.Mock
}

func (m *mockUserRepository) Create(dto domain.RegisterDTO) (*domain.User, error) {
	args := m.Called(dto)
	user, _ := args.Get(0).(*domain.User)
	return user, args.Error(1)
}

func (m *mockUserRepository) GetByEmail(email string) (*domain.User, error) {
	args := m.Called(email)
	user, _ := args.Get(0).(*domain.User)
	return user, args.Error(1)
}

type mockWalletRepository struct {
	mock.Mock
}

func (m *mockWalletRepository) MakeOperation(walletID string, operationType domain.OperationType, amount float64) error {
	args := m.Called(walletID, operationType, amount)
	return args.Error(0)
}

func (m *mockWalletRepository) GetWalletById(walletID string) (*domain.Wallet, error) {
	args := m.Called(walletID)
	wallet, _ := args.Get(0).(*domain.Wallet)
	return wallet, args.Error(1)
}

func (m *mockWalletRepository) GetWalletByUserId(userID int) (*domain.Wallet, error) {
	args := m.Called(userID)
	wallet, _ := args.Get(0).(*domain.Wallet)
	return wallet, args.Error(1)
}

func (m *mockWalletRepository) CreateWallet(userID int) (*domain.Wallet, error) {
	args := m.Called(userID)
	wallet, _ := args.Get(0).(*domain.Wallet)
	return wallet, args.Error(1)
}

func newAuthService(t *testing.T) (domain.AuthService, *mockUserRepository, *mockWalletRepository) {
	repo := new(mockUserRepository)
	repo.Test(t)

	walletRepo := new(mockWalletRepository)
	walletRepo.Test(t)

	authCfg := config.AuthConfig{
		JwtAuthSecret: "test-secret",
		TokenTTL:      time.Hour,
	}

	return NewService(repo, walletRepo, authCfg, zap.NewNop()), repo, walletRepo
}

func TestService_Register(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		svc, repo, walletRepo := newAuthService(t)

		repo.On("GetByEmail", "new@example.com").Return(nil, domain.ErrNotFound)
		repo.On("Create", mock.MatchedBy(func(d domain.RegisterDTO) bool {
			return d.Email == "new@example.com" &&
				bcrypt.CompareHashAndPassword([]byte(d.Password), []byte("pass1234")) == nil
		})).Return(&domain.User{ID: 1, Email: "new@example.com"}, nil)
		walletRepo.On("CreateWallet", 1).Return(&domain.Wallet{UUID: "w1", UserId: 1}, nil)

		token, err := svc.Register(domain.RegisterDTO{Email: "new@example.com", Password: "pass1234"})

		require.NoError(t, err)
		assert.NotEmpty(t, token)
		repo.AssertExpectations(t)
		walletRepo.AssertExpectations(t)
	})

	t.Run("wallet creation failure does not fail registration", func(t *testing.T) {
		svc, repo, walletRepo := newAuthService(t)

		repo.On("GetByEmail", "new2@example.com").Return(nil, domain.ErrNotFound)
		repo.On("Create", mock.Anything).Return(&domain.User{ID: 3, Email: "new2@example.com"}, nil)
		walletRepo.On("CreateWallet", 3).Return(nil, errors.New("insert failed"))

		token, err := svc.Register(domain.RegisterDTO{Email: "new2@example.com", Password: "pass1234"})

		require.NoError(t, err)
		assert.NotEmpty(t, token)
	})

	t.Run("empty email", func(t *testing.T) {
		svc, repo, _ := newAuthService(t)

		token, err := svc.Register(domain.RegisterDTO{Email: "", Password: "pass1234"})

		require.Error(t, err)
		assert.Empty(t, token)
		repo.AssertNotCalled(t, "GetByEmail", mock.Anything)
	})

	t.Run("empty password", func(t *testing.T) {
		svc, repo, _ := newAuthService(t)

		token, err := svc.Register(domain.RegisterDTO{Email: "a@b.com", Password: ""})

		require.Error(t, err)
		assert.Empty(t, token)
		repo.AssertNotCalled(t, "GetByEmail", mock.Anything)
	})

	t.Run("user already exists", func(t *testing.T) {
		svc, repo, _ := newAuthService(t)

		repo.On("GetByEmail", "dup@example.com").Return(&domain.User{ID: 2, Email: "dup@example.com"}, nil)

		token, err := svc.Register(domain.RegisterDTO{Email: "dup@example.com", Password: "pass1234"})

		require.Error(t, err)
		assert.Empty(t, token)
		repo.AssertNotCalled(t, "Create", mock.Anything)
	})

	t.Run("lookup error propagates", func(t *testing.T) {
		svc, repo, _ := newAuthService(t)

		repo.On("GetByEmail", "x@example.com").Return(nil, errors.New("db is down"))

		token, err := svc.Register(domain.RegisterDTO{Email: "x@example.com", Password: "pass1234"})

		require.EqualError(t, err, "db is down")
		assert.Empty(t, token)
		repo.AssertNotCalled(t, "Create", mock.Anything)
	})

	t.Run("create error propagates", func(t *testing.T) {
		svc, repo, _ := newAuthService(t)

		repo.On("GetByEmail", "y@example.com").Return(nil, domain.ErrNotFound)
		repo.On("Create", mock.Anything).Return(nil, errors.New("insert failed"))

		token, err := svc.Register(domain.RegisterDTO{Email: "y@example.com", Password: "pass1234"})

		require.EqualError(t, err, "insert failed")
		assert.Empty(t, token)
	})
}

func TestService_Login(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		svc, repo, _ := newAuthService(t)

		hash, err := bcrypt.GenerateFromPassword([]byte("secret123"), bcrypt.DefaultCost)
		require.NoError(t, err)

		repo.On("GetByEmail", "a@b.com").Return(&domain.User{ID: 7, Email: "a@b.com", Password: string(hash)}, nil)

		token, err := svc.Login(domain.LoginDTO{Email: "a@b.com", Password: "secret123"})

		require.NoError(t, err)
		require.NotEmpty(t, token)

		userID, err := svc.ValidateToken(token)
		require.NoError(t, err)
		assert.Equal(t, 7, userID)
	})

	t.Run("wrong password", func(t *testing.T) {
		svc, repo, _ := newAuthService(t)

		hash, err := bcrypt.GenerateFromPassword([]byte("secret123"), bcrypt.DefaultCost)
		require.NoError(t, err)

		repo.On("GetByEmail", "a@b.com").Return(&domain.User{ID: 7, Email: "a@b.com", Password: string(hash)}, nil)

		token, err := svc.Login(domain.LoginDTO{Email: "a@b.com", Password: "wrong"})

		require.Error(t, err)
		assert.Empty(t, token)
	})

	t.Run("user not found", func(t *testing.T) {
		svc, repo, _ := newAuthService(t)

		repo.On("GetByEmail", "missing@b.com").Return(nil, domain.ErrNotFound)

		token, err := svc.Login(domain.LoginDTO{Email: "missing@b.com", Password: "whatever"})

		require.Error(t, err)
		assert.Empty(t, token)
	})
}

func TestService_ValidateToken(t *testing.T) {
	authCfg := config.AuthConfig{JwtAuthSecret: "test-secret", TokenTTL: time.Hour}
	svc := NewService(new(mockUserRepository), new(mockWalletRepository), authCfg, zap.NewNop())

	sign := func(secret string, claims jwt.MapClaims) string {
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		signed, err := token.SignedString([]byte(secret))
		require.NoError(t, err)
		return signed
	}

	t.Run("valid token", func(t *testing.T) {
		tokenStr := sign("test-secret", jwt.MapClaims{
			"user_id": float64(42),
			"exp":     time.Now().Add(time.Hour).Unix(),
		})

		userID, err := svc.ValidateToken(tokenStr)

		require.NoError(t, err)
		assert.Equal(t, 42, userID)
	})

	t.Run("expired token", func(t *testing.T) {
		tokenStr := sign("test-secret", jwt.MapClaims{
			"user_id": float64(42),
			"exp":     time.Now().Add(-time.Hour).Unix(),
		})

		_, err := svc.ValidateToken(tokenStr)

		require.Error(t, err)
	})

	t.Run("wrong secret", func(t *testing.T) {
		tokenStr := sign("other-secret", jwt.MapClaims{
			"user_id": float64(42),
			"exp":     time.Now().Add(time.Hour).Unix(),
		})

		_, err := svc.ValidateToken(tokenStr)

		require.Error(t, err)
	})

	t.Run("malformed token", func(t *testing.T) {
		_, err := svc.ValidateToken("not-a-jwt")

		require.Error(t, err)
	})
}
