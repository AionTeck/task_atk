package domain

import "time"

type OperationType string
type OperationStatus string

const (
	OperationTypeDeposit  OperationType = "deposit"
	OperationTypeWithdraw OperationType = "withdraw"
)

const (
	OperationStatusSuccess OperationStatus = "success"
	OperationStatusFailure OperationStatus = "failure"
)

type Wallet struct {
	UUID      string    `json:"id"`
	UserId    int       `json:"user_id"`
	Balance   float64   `json:"balance"`
	UpdatedAt time.Time `json:"updated_at"`
	CreatedAt time.Time `json:"created_at"`
}

type MakeOperationDto struct {
	WalletId      string        `json:"wallet_id" binding:"required"`
	OperationType OperationType `json:"operation_type" binding:"required,oneof=deposit withdraw"`
	Amount        float64       `json:"amount" binding:"required,min=1"`
}

type MakeOperationResultDto struct {
	WalletId        string          `json:"wallet_id"`
	OperationStatus OperationStatus `json:"operation_status"`
	Error           string          `json:"error,omitempty"`
}

type WalletRepository interface {
	MakeOperation(walletID string, operationType OperationType, amount float64) error
	GetWalletById(walletID string) (*Wallet, error)
	GetWalletByUserId(userID int) (*Wallet, error)
	CreateWallet(userID int) (*Wallet, error)
}

type WalletService interface {
	MakeOperation(dto MakeOperationDto) (*Wallet, error)
	GetWallet(userID int) (*Wallet, error)
	GetWalletById(walletID string) (*Wallet, error)
}
