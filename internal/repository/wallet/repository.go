package wallet

import (
	"context"
	"errors"
	"task_atk/internal/domain"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

type repository struct {
	ctx          context.Context
	pool         *pgxpool.Pool
	logger       *zap.Logger
	queryTimeout time.Duration
}

func NewRepository(ctx context.Context, pool *pgxpool.Pool, logger *zap.Logger, queryTimeout time.Duration) domain.WalletRepository {
	return &repository{ctx: ctx, pool: pool, logger: logger, queryTimeout: queryTimeout}
}

func (r *repository) MakeOperation(walletID string, operationType domain.OperationType, amount float64) error {
	ctx, cancel := context.WithTimeout(r.ctx, r.queryTimeout)
	defer cancel()

	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}

	defer func() {
		if err := tx.Rollback(context.Background()); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
			r.logger.Error("rollback", zap.Error(err))
		}
	}()

	var balance float64
	err = tx.QueryRow(ctx,
		`SELECT balance FROM wallets WHERE id = $1 FOR UPDATE`,
		walletID,
	).Scan(&balance)
	if err != nil {
		return err
	}

	delta := amount
	if operationType == domain.OperationTypeWithdraw {
		if balance < amount {
			return domain.ErrInsufficientFunds
		}
		delta = -amount
	}

	if balance+delta < 0 {
		return domain.ErrInsufficientFunds
	}

	if _, err := tx.Exec(ctx,
		`INSERT INTO wallet_operations (wallet_id, operation_type, amount) VALUES ($1, $2, $3)`,
		walletID, operationType, amount,
	); err != nil {
		return err
	}

	if _, err := tx.Exec(ctx,
		`UPDATE wallets SET balance = balance + $1, updated_at = now() WHERE id = $2`,
		delta, walletID,
	); err != nil {
		return err
	}

	err = tx.Commit(ctx)
	if err != nil {
		return err
	}

	return nil
}

func (r *repository) GetWalletById(walletID string) (*domain.Wallet, error) {
	ctx, cancel := context.WithTimeout(r.ctx, r.queryTimeout)
	defer cancel()

	var wallet domain.Wallet

	err := r.pool.QueryRow(ctx,
		`SELECT id, user_id, balance, updated_at, created_at FROM wallets WHERE id = $1`,
		walletID,
	).Scan(&wallet.UUID, &wallet.UserId, &wallet.Balance, &wallet.UpdatedAt, &wallet.CreatedAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}

	if err != nil {
		return nil, err
	}

	return &wallet, err
}

func (r *repository) GetWalletByUserId(userID int) (*domain.Wallet, error) {
	ctx, cancel := context.WithTimeout(r.ctx, r.queryTimeout)
	defer cancel()

	var wallet domain.Wallet
	err := r.pool.QueryRow(ctx,
		`SELECT id, user_id, balance, updated_at, created_at FROM wallets WHERE user_id = $1`,
		userID,
	).Scan(&wallet.UUID, &wallet.UserId, &wallet.Balance, &wallet.UpdatedAt, &wallet.CreatedAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}

	if err != nil {
		return nil, err
	}

	return &wallet, err
}

func (r *repository) CreateWallet(userID int) (*domain.Wallet, error) {
	ctx, cancel := context.WithTimeout(r.ctx, r.queryTimeout)
	defer cancel()

	wallet := &domain.Wallet{
		UUID:      uuid.New().String(),
		UserId:    userID,
		Balance:   0,
		UpdatedAt: time.Now(),
		CreatedAt: time.Now(),
	}

	err := r.pool.QueryRow(ctx,
		`INSERT INTO wallets (id, user_id, balance, updated_at, created_at) VALUES ($1, $2, $3, $4, $5)
				RETURNING id, user_id, balance, updated_at, created_at`,
		wallet.UUID, wallet.UserId, wallet.Balance, wallet.UpdatedAt, wallet.CreatedAt,
	).Scan(&wallet.UUID, &wallet.UserId, &wallet.Balance, &wallet.UpdatedAt, &wallet.CreatedAt)

	if err != nil {
		r.logger.Error("create wallet", zap.Error(err))
		return nil, err
	}

	return wallet, nil
}
