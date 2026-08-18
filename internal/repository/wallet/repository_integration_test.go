//go:build integration

package wallet

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"task_atk/internal/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"go.uber.org/zap"
)

func setupTestDB(t *testing.T) *pgxpool.Pool {
	t.Helper()
	ctx := context.Background()

	container, err := postgres.Run(ctx, "postgres:16",
		postgres.WithDatabase("wallets_test"),
		postgres.WithUsername("postgres"),
		postgres.WithPassword("postgres"),
		postgres.BasicWaitStrategies(),
	)
	if err != nil {
		t.Skipf("docker недоступен, пропускаю интеграционный тест: %v", err)
	}
	t.Cleanup(func() {
		_ = container.Terminate(context.Background())
	})

	connStr, err := container.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)

	sqlDB, err := sql.Open("pgx", connStr)
	require.NoError(t, err)
	defer sqlDB.Close()

	require.NoError(t, goose.SetDialect("postgres"))

	_, thisFile, _, _ := runtime.Caller(0)
	migrationsDir := filepath.Join(filepath.Dir(thisFile), "..", "..", "..", "migrations")
	require.NoError(t, goose.Up(sqlDB, migrationsDir))

	pool, err := pgxpool.New(ctx, connStr)
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	return pool
}

func createTestWallet(t *testing.T, pool *pgxpool.Pool, initialBalance float64) string {
	t.Helper()
	ctx := context.Background()

	var userID int
	err := pool.QueryRow(ctx,
		`INSERT INTO users (email, password) VALUES ($1, 'x') RETURNING id`,
		fmt.Sprintf("user-%s@example.com", uuid.New()),
	).Scan(&userID)
	require.NoError(t, err)

	walletID := uuid.New().String()
	_, err = pool.Exec(ctx,
		`INSERT INTO wallets (id, user_id, balance) VALUES ($1, $2, $3)`,
		walletID, userID, initialBalance,
	)
	require.NoError(t, err)

	return walletID
}

func TestRepository_MakeOperation_ConcurrentDeposits(t *testing.T) {
	pool := setupTestDB(t)
	repo := NewRepository(context.Background(), pool, zap.NewNop(), 5*time.Second)

	walletID := createTestWallet(t, pool, 0)

	const (
		goroutines = 300
		amount     = 10.0
	)

	var wg sync.WaitGroup
	var failed atomic.Int64

	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := repo.MakeOperation(walletID, domain.OperationTypeDeposit, amount); err != nil {
				failed.Add(1)
			}
		}()
	}
	wg.Wait()

	require.Zero(t, failed.Load(), "ни один депозит не должен был завершиться ошибкой")

	wallet, err := repo.GetWalletById(walletID)
	require.NoError(t, err)
	require.InDelta(t, goroutines*amount, wallet.Balance, 0.0001,
		"итоговый баланс должен точно равняться сумме всех депозитов - если меньше, апдейты терялись под конкуренцией")
}

func TestRepository_MakeOperation_ConcurrentMixed(t *testing.T) {
	pool := setupTestDB(t)
	repo := NewRepository(context.Background(), pool, zap.NewNop(), 5*time.Second)

	const initialBalance = 1000.0
	walletID := createTestWallet(t, pool, initialBalance)

	const (
		goroutines = 300
		amount     = 5.0
	)

	var wg sync.WaitGroup
	var deposited, withdrawn atomic.Int64
	var unexpectedErrs atomic.Int64

	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()

			opType := domain.OperationTypeDeposit
			if i%2 == 1 {
				opType = domain.OperationTypeWithdraw
			}

			err := repo.MakeOperation(walletID, opType, amount)
			switch {
			case err == nil && opType == domain.OperationTypeDeposit:
				deposited.Add(int64(amount * 100))
			case err == nil && opType == domain.OperationTypeWithdraw:
				withdrawn.Add(int64(amount * 100))
			case err == domain.ErrInsufficientFunds:
			default:
				unexpectedErrs.Add(1)
			}
		}(i)
	}
	wg.Wait()

	require.Zero(t, unexpectedErrs.Load(), "не должно быть никаких ошибок, кроме ErrInsufficientFunds")

	wallet, err := repo.GetWalletById(walletID)
	require.NoError(t, err)
	require.GreaterOrEqual(t, wallet.Balance, 0.0, "баланс не должен уходить в минус")

	expected := initialBalance + float64(deposited.Load())/100 - float64(withdrawn.Load())/100
	require.InDelta(t, expected, wallet.Balance, 0.0001,
		"баланс должен точно соответствовать сумме успешных операций - расхождение значит потерянный апдейт")
}
