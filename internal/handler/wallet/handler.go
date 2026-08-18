package wallet

import (
	"context"
	"errors"
	"net/http"
	"task_atk/internal/domain"
	"task_atk/internal/httputil"
	"task_atk/internal/middleware/auth"

	"github.com/gin-gonic/gin"
)

type controller struct {
	ctx         context.Context
	service     domain.WalletService
	authService domain.AuthService
}

func NewController(ctx context.Context, rg *gin.RouterGroup, service domain.WalletService, authService domain.AuthService) {
	c := &controller{ctx: ctx, service: service}

	rg.Use(auth.AuthMiddleware(authService))
	rg.GET("/my-wallet/", c.GetMyWallet)
	rg.POST("/wallet", c.MakeOperation)
	rg.GET("/wallets/:WALLET_UUID", c.GetWalletById)
}

// GetMyWallet
// @Summary     Мой кошелек
// @Tags        wallet
// @Security    BearerAuth
// @Success     200 {array}  domain.Wallet
// @Failure     401 {object} map[string]string
// @Router      /my-wallet [get]
func (c *controller) GetMyWallet(ginCtx *gin.Context) {
	userId := ginCtx.MustGet(auth.UserIDKey).(int)

	wallet, err := c.service.GetWallet(userId)
	if err != nil {
		httputil.Handle(ginCtx, err)
		return
	}

	ginCtx.JSON(http.StatusOK, wallet)
}

// GetWalletById
// @Summary     Баланс кошелька по id
// @Tags        wallet
// @Security    BearerAuth
// @Param 		WALLET_UUID path string true "UUID кошелька"
// @Success     200 {object} domain.Wallet
// @Failure     400 {object} map[string]string
// @Failure     401 {object} map[string]string
// @Failure     404 {object} map[string]string
// @Router      /wallets/{WALLET_UUID} [get]
func (c *controller) GetWalletById(ginCtx *gin.Context) {
	walletID := ginCtx.Param("WALLET_UUID")
	if walletID == "" {
		ginCtx.JSON(http.StatusBadRequest, gin.H{"error": "wallet id is required"})
		return
	}

	wallet, err := c.service.GetWalletById(walletID)
	if err != nil {
		httputil.Handle(ginCtx, err)
		return
	}

	ginCtx.JSON(http.StatusOK, wallet)
}

// MakeOperation
// @Summary     Сделать операцию
// @Tags        wallet
// @Security    BearerAuth
// @Accept      json
// @Produce     json
// @Param       body body domain.MakeOperationDto true "Данные операции"
// @Success     200 {array}  domain.MakeOperationResultDto
// @Failure     401 {object} map[string]string
// @Router      /wallet [post]
func (c *controller) MakeOperation(ginCtx *gin.Context) {
	var dto domain.MakeOperationDto
	if err := ginCtx.Bind(&dto); err != nil {
		ginCtx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	wallet, err := c.service.MakeOperation(dto)
	if errors.Is(err, domain.ErrValidationFailed) || errors.Is(err, domain.ErrNotFound) || errors.Is(err, domain.UnexpectedServiceErr) {
		httputil.Handle(ginCtx, err)
		return
	}
	if errors.Is(err, domain.ErrInsufficientFunds) {
		ginCtx.JSON(http.StatusOK, domain.MakeOperationResultDto{
			WalletId:        dto.WalletId,
			OperationStatus: domain.OperationStatusFailure,
			Error:           domain.ErrInsufficientFunds.Error(),
		})
		return
	}
	if err != nil {
		ginCtx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ginCtx.JSON(http.StatusOK, domain.MakeOperationResultDto{
		WalletId:        wallet.UUID,
		OperationStatus: domain.OperationStatusSuccess,
	})
}
