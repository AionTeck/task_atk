package wallet

import (
	"errors"
	"task_atk/internal/domain"
	"task_atk/pkg/config"

	"go.uber.org/zap"
)

type service struct {
	repository domain.WalletRepository
	logger     *zap.Logger
	authCfg    config.AuthConfig
}

func NewService(repo domain.WalletRepository, authCfg config.AuthConfig, logger *zap.Logger) domain.WalletService {
	return &service{repository: repo, logger: logger, authCfg: authCfg}
}

func (s *service) MakeOperation(dto domain.MakeOperationDto) (*domain.Wallet, error) {
	if dto.Amount <= 0 {
		return nil, domain.ErrValidationFailed
	}

	wallet, err := s.repository.GetWalletById(dto.WalletId)
	if errors.Is(err, domain.ErrNotFound) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		s.logger.Error("repository.GetWalletByUserId", zap.Error(err))
		return nil, domain.UnexpectedServiceErr
	}

	err = s.repository.MakeOperation(dto.WalletId, dto.OperationType, dto.Amount)
	if errors.Is(err, domain.ErrInsufficientFunds) {
		return nil, domain.ErrInsufficientFunds
	}
	if err != nil {
		s.logger.Error("repository.MakeOperation", zap.Error(err))
		return nil, err
	}

	return wallet, nil
}

func (s *service) GetWallet(userID int) (*domain.Wallet, error) {
	wallet, err := s.repository.GetWalletByUserId(userID)
	if errors.Is(err, domain.ErrNotFound) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		s.logger.Error("repository.GetWalletByUserId", zap.Error(err))
		return nil, err
	}

	return wallet, nil
}

func (s *service) GetWalletById(walletID string) (*domain.Wallet, error) {
	wallet, err := s.repository.GetWalletById(walletID)
	if errors.Is(err, domain.ErrNotFound) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		s.logger.Error("repository.GetWalletById", zap.Error(err))
		return nil, err
	}

	return wallet, nil
}
