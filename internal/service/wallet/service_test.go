package wallet

import (
	"errors"
	"testing"

	"task_atk/internal/domain"
	"task_atk/pkg/config"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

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

func newWalletService(t *testing.T) (domain.WalletService, *mockWalletRepository) {
	repo := new(mockWalletRepository)
	repo.Test(t)

	return NewService(repo, config.AuthConfig{}, zap.NewNop()), repo
}

func TestService_MakeOperation(t *testing.T) {
	t.Run("invalid amount", func(t *testing.T) {
		svc, repo := newWalletService(t)

		wallet, err := svc.MakeOperation(domain.MakeOperationDto{
			WalletId:      "w1",
			OperationType: domain.OperationTypeDeposit,
			Amount:        0,
		})

		require.ErrorIs(t, err, domain.ErrValidationFailed)
		assert.Nil(t, wallet)
		repo.AssertNotCalled(t, "GetWalletById", mock.Anything)
	})

	t.Run("wallet not found", func(t *testing.T) {
		svc, repo := newWalletService(t)

		repo.On("GetWalletById", "w1").Return(nil, domain.ErrNotFound)

		wallet, err := svc.MakeOperation(domain.MakeOperationDto{
			WalletId:      "w1",
			OperationType: domain.OperationTypeDeposit,
			Amount:        100,
		})

		require.ErrorIs(t, err, domain.ErrNotFound)
		assert.Nil(t, wallet)
		repo.AssertNotCalled(t, "MakeOperation", mock.Anything, mock.Anything, mock.Anything)
	})

	t.Run("unexpected lookup error", func(t *testing.T) {
		svc, repo := newWalletService(t)

		repo.On("GetWalletById", "w1").Return(nil, errors.New("connection reset"))

		wallet, err := svc.MakeOperation(domain.MakeOperationDto{
			WalletId:      "w1",
			OperationType: domain.OperationTypeDeposit,
			Amount:        100,
		})

		require.ErrorIs(t, err, domain.UnexpectedServiceErr)
		assert.Nil(t, wallet)
	})

	t.Run("insufficient funds", func(t *testing.T) {
		svc, repo := newWalletService(t)

		repo.On("GetWalletById", "w1").Return(&domain.Wallet{UUID: "w1"}, nil)
		repo.On("MakeOperation", "w1", domain.OperationTypeWithdraw, 500.0).Return(domain.ErrInsufficientFunds)

		wallet, err := svc.MakeOperation(domain.MakeOperationDto{
			WalletId:      "w1",
			OperationType: domain.OperationTypeWithdraw,
			Amount:        500,
		})

		require.ErrorIs(t, err, domain.ErrInsufficientFunds)
		assert.Nil(t, wallet)
	})

	t.Run("repository error on operation propagates", func(t *testing.T) {
		svc, repo := newWalletService(t)

		repo.On("GetWalletById", "w1").Return(&domain.Wallet{UUID: "w1"}, nil)
		repo.On("MakeOperation", "w1", domain.OperationTypeDeposit, 100.0).Return(errors.New("tx failed"))

		wallet, err := svc.MakeOperation(domain.MakeOperationDto{
			WalletId:      "w1",
			OperationType: domain.OperationTypeDeposit,
			Amount:        100,
		})

		require.EqualError(t, err, "tx failed")
		assert.Nil(t, wallet)
	})

	t.Run("success", func(t *testing.T) {
		svc, repo := newWalletService(t)

		repo.On("GetWalletById", "w1").Return(&domain.Wallet{UUID: "w1", Balance: 100}, nil)
		repo.On("MakeOperation", "w1", domain.OperationTypeDeposit, 50.0).Return(nil)

		wallet, err := svc.MakeOperation(domain.MakeOperationDto{
			WalletId:      "w1",
			OperationType: domain.OperationTypeDeposit,
			Amount:        50,
		})

		require.NoError(t, err)
		require.NotNil(t, wallet)
		assert.Equal(t, "w1", wallet.UUID)
	})
}

func TestService_GetWallet(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		svc, repo := newWalletService(t)

		repo.On("GetWalletByUserId", 1).Return(&domain.Wallet{UUID: "w1", UserId: 1}, nil)

		wallet, err := svc.GetWallet(1)

		require.NoError(t, err)
		require.NotNil(t, wallet)
		assert.Equal(t, "w1", wallet.UUID)
	})

	t.Run("not found", func(t *testing.T) {
		svc, repo := newWalletService(t)

		repo.On("GetWalletByUserId", 2).Return(nil, domain.ErrNotFound)

		wallet, err := svc.GetWallet(2)

		require.ErrorIs(t, err, domain.ErrNotFound)
		assert.Nil(t, wallet)
	})

	t.Run("repository error propagates", func(t *testing.T) {
		svc, repo := newWalletService(t)

		repo.On("GetWalletByUserId", 3).Return(nil, errors.New("db down"))

		wallet, err := svc.GetWallet(3)

		require.EqualError(t, err, "db down")
		assert.Nil(t, wallet)
	})
}

func TestService_GetWalletById(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		svc, repo := newWalletService(t)

		repo.On("GetWalletById", "w1").Return(&domain.Wallet{UUID: "w1", UserId: 1}, nil)

		wallet, err := svc.GetWalletById("w1")

		require.NoError(t, err)
		require.NotNil(t, wallet)
		assert.Equal(t, "w1", wallet.UUID)
	})

	t.Run("not found", func(t *testing.T) {
		svc, repo := newWalletService(t)

		repo.On("GetWalletById", "missing").Return(nil, domain.ErrNotFound)

		wallet, err := svc.GetWalletById("missing")

		require.ErrorIs(t, err, domain.ErrNotFound)
		assert.Nil(t, wallet)
	})

	t.Run("repository error propagates", func(t *testing.T) {
		svc, repo := newWalletService(t)

		repo.On("GetWalletById", "w2").Return(nil, errors.New("db down"))

		wallet, err := svc.GetWalletById("w2")

		require.EqualError(t, err, "db down")
		assert.Nil(t, wallet)
	})
}
