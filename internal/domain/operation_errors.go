package domain

import "errors"

var (
	ErrInsufficientFunds = errors.New("insufficient funds debit")
)
