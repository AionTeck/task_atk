package main

import (
	"context"
	"errors"
	"log"
	"syscall"
	"task_atk/docs"

	authHandler "task_atk/internal/handler/auth"
	walletHandler "task_atk/internal/handler/wallet"
	authRepository "task_atk/internal/repository/auth"
	walletRepository "task_atk/internal/repository/wallet"
	authService "task_atk/internal/service/auth"
	walletService "task_atk/internal/service/wallet"

	"task_atk/pkg/config"
	pkgLogger "task_atk/pkg/logger"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"go.uber.org/zap"
)

// @title           Wallet App API
// @version         1.0
// @description     API для управления кошельком
// @host
// @BasePath        /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("error loading config:", err)
	}

	logger, loggerDefer := initLogger(cfg.Application.LogLevel)
	defer loggerDefer(logger)

	docs.SwaggerInfo.Host = cfg.Swagger.Host

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, cfg.Database.URL)
	if err != nil {
		logger.Fatal("error connecting to database", zap.Error(err))
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		logger.Fatal("database unavailable:", zap.Error(err))
	}

	r := gin.Default()
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	initApiHandlers(ctx, pool, *cfg, logger, r)

	err = r.Run(":" + cfg.Server.Port)
	if err != nil {
		logger.Fatal("error starting server", zap.Error(err))
		return
	}
}

func initLogger(logLevel string) (logger *zap.Logger, loggerDefer func(logger *zap.Logger)) {
	loggerOptions := pkgLogger.Options{
		Level: logLevel,
	}

	loggerDefer = func(logger *zap.Logger) {
		func(logger *zap.Logger) {
			err := logger.Sync()
			if err != nil && !errors.Is(err, syscall.EINVAL) {
				log.Fatalf("failed to sync logger: %v", err)
			}
		}(logger)
	}

	return pkgLogger.New(loggerOptions), loggerDefer
}

func initApiHandlers(ctx context.Context, pool *pgxpool.Pool, cfg config.Config, logger *zap.Logger, r *gin.Engine) {
	api := r.Group("/")

	walletRepo := walletRepository.NewRepository(ctx, pool, logger)
	walletSvc := walletService.NewService(walletRepo, cfg.Auth, logger)

	authRepo := authRepository.NewRepository(pool)
	authSvc := authService.NewService(authRepo, walletRepo, cfg.Auth, logger)

	authHandler.NewController(ctx, api, authSvc)
	walletHandler.NewController(ctx, api, walletSvc, authSvc)
}
