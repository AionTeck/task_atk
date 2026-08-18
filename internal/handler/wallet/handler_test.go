package wallet

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"task_atk/internal/middleware/auth"
	"testing"

	"task_atk/internal/domain"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type mockWalletService struct {
	mock.Mock
}

func (m *mockWalletService) MakeOperation(dto domain.MakeOperationDto) (*domain.Wallet, error) {
	args := m.Called(dto)
	wallet, _ := args.Get(0).(*domain.Wallet)
	return wallet, args.Error(1)
}

func (m *mockWalletService) GetWallet(userID int) (*domain.Wallet, error) {
	args := m.Called(userID)
	wallet, _ := args.Get(0).(*domain.Wallet)
	return wallet, args.Error(1)
}

func (m *mockWalletService) GetWalletById(walletID string) (*domain.Wallet, error) {
	args := m.Called(walletID)
	wallet, _ := args.Get(0).(*domain.Wallet)
	return wallet, args.Error(1)
}

func TestController_GetWalletById(t *testing.T) {
	gin.SetMode(gin.TestMode)

	const walletUUID = "37dc0a5e-2312-4685-bf52-55960065deb1"

	t.Run("success", func(t *testing.T) {
		mockSvc := new(mockWalletService)
		mockSvc.On("GetWalletById", walletUUID).Return(&domain.Wallet{UUID: walletUUID, UserId: 5, Balance: 100}, nil)

		c := &controller{service: mockSvc}

		w := httptest.NewRecorder()
		ctx, _ := gin.CreateTestContext(w)

		ctx.Params = gin.Params{{Key: "WALLET_UUID", Value: walletUUID}}

		c.GetWalletById(ctx)

		assert.Equal(t, http.StatusOK, w.Code)

		var got domain.Wallet
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &got))
		assert.Equal(t, walletUUID, got.UUID)

		mockSvc.AssertExpectations(t)
	})

	t.Run("empty id", func(t *testing.T) {
		mockSvc := new(mockWalletService)
		c := &controller{service: mockSvc}

		w := httptest.NewRecorder()
		ctx, _ := gin.CreateTestContext(w)
		ctx.Params = gin.Params{{Key: "WALLET_UUID", Value: ""}}

		c.GetWalletById(ctx)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "GetWalletById", mock.Anything)
	})

	t.Run("not found", func(t *testing.T) {
		mockSvc := new(mockWalletService)
		mockSvc.On("GetWalletById", walletUUID).Return(nil, domain.ErrNotFound)

		c := &controller{service: mockSvc}

		w := httptest.NewRecorder()
		ctx, _ := gin.CreateTestContext(w)
		ctx.Params = gin.Params{{Key: "WALLET_UUID", Value: walletUUID}}

		c.GetWalletById(ctx)

		assert.Equal(t, http.StatusNotFound, w.Code)
	})
}

func TestController_GetMyWallet(t *testing.T) {
	gin.SetMode(gin.TestMode)
	t.Run("success", func(t *testing.T) {
		mockSvc := new(mockWalletService)
		mockSvc.On("GetWallet", 5).Return(&domain.Wallet{UUID: "w-1", UserId: 5, Balance: 100}, nil)

		c := &controller{service: mockSvc}

		w := httptest.NewRecorder()
		ctx, _ := gin.CreateTestContext(w)

		ctx.Set(auth.UserIDKey, 5)
		c.GetMyWallet(ctx)

		assert.Equal(t, http.StatusOK, w.Code)

		var got domain.Wallet
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &got))
		assert.Equal(t, 5, got.UserId)

		mockSvc.AssertExpectations(t)
	})
	t.Run("not found", func(t *testing.T) {
		mockSvc := new(mockWalletService)
		mockSvc.On("GetWallet", 5).Return(nil, domain.ErrNotFound)

		c := &controller{service: mockSvc}

		w := httptest.NewRecorder()
		ctx, _ := gin.CreateTestContext(w)

		ctx.Set(auth.UserIDKey, 5)
		c.GetMyWallet(ctx)

		assert.Equal(t, http.StatusNotFound, w.Code)

		var got domain.Wallet
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &got))
		assert.Equal(t, 0, got.UserId)

		mockSvc.AssertExpectations(t)
	})
}

func TestController_MakeOperation(t *testing.T) {
	gin.SetMode(gin.TestMode)
	t.Run("success", func(t *testing.T) {
		mockSvc := new(mockWalletService)
		mockSvc.On("MakeOperation", domain.MakeOperationDto{
			WalletId:      "w-1",
			OperationType: domain.OperationTypeDeposit,
			Amount:        100,
		}).Return(&domain.Wallet{UUID: "w-1", UserId: 5, Balance: 100}, nil)

		c := &controller{service: mockSvc}

		w := httptest.NewRecorder()
		ctx, _ := gin.CreateTestContext(w)
		body, _ := json.Marshal(domain.MakeOperationDto{
			WalletId:      "w-1",
			OperationType: domain.OperationTypeDeposit,
			Amount:        100,
		})

		req := httptest.NewRequest(http.MethodPost, "/wallet", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")

		ctx.Request = req

		c.MakeOperation(ctx)

		assert.Equal(t, http.StatusOK, w.Code)

		var got domain.MakeOperationResultDto
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &got))
		assert.Equal(t, domain.OperationStatusSuccess, got.OperationStatus)
		assert.Equal(t, "w-1", got.WalletId)

		mockSvc.AssertExpectations(t)
	})
	t.Run("not found", func(t *testing.T) {
		mockSvc := new(mockWalletService)
		mockSvc.On("MakeOperation", domain.MakeOperationDto{
			WalletId:      "w-1",
			OperationType: domain.OperationTypeDeposit,
			Amount:        100,
		}).Return(nil, domain.ErrNotFound)

		c := &controller{service: mockSvc}

		w := httptest.NewRecorder()
		ctx, _ := gin.CreateTestContext(w)
		body, _ := json.Marshal(domain.MakeOperationDto{
			WalletId:      "w-1",
			OperationType: domain.OperationTypeDeposit,
			Amount:        100,
		})

		req := httptest.NewRequest(http.MethodPost, "/wallet", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")

		ctx.Request = req

		c.MakeOperation(ctx)

		assert.Equal(t, http.StatusNotFound, w.Code)

		var got domain.MakeOperationResultDto
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &got))
		assert.Equal(t, "", got.WalletId)

		mockSvc.AssertExpectations(t)
	})
	t.Run("insufficient funds debit", func(t *testing.T) {
		mockSvc := new(mockWalletService)
		mockSvc.On("MakeOperation", domain.MakeOperationDto{
			WalletId:      "w-1",
			OperationType: domain.OperationTypeDeposit,
			Amount:        100,
		}).Return(nil, domain.ErrInsufficientFunds)

		c := &controller{service: mockSvc}

		w := httptest.NewRecorder()
		ctx, _ := gin.CreateTestContext(w)
		body, _ := json.Marshal(domain.MakeOperationDto{
			WalletId:      "w-1",
			OperationType: domain.OperationTypeDeposit,
			Amount:        100,
		})

		req := httptest.NewRequest(http.MethodPost, "/wallet", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")

		ctx.Request = req

		c.MakeOperation(ctx)

		assert.Equal(t, http.StatusOK, w.Code)

		var got domain.MakeOperationResultDto
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &got))
		assert.Equal(t, "w-1", got.WalletId)
		assert.Equal(t, domain.OperationStatusFailure, got.OperationStatus)
		assert.Equal(t, domain.ErrInsufficientFunds.Error(), got.Error)

		mockSvc.AssertExpectations(t)
	})
}
