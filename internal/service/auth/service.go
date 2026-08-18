package service

import (
	"errors"
	"fmt"
	"task_atk/internal/domain"
	"task_atk/pkg/config"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

type service struct {
	repo       domain.UserRepository
	walletRepo domain.WalletRepository
	authCfg    config.AuthConfig
	logger     *zap.Logger
}

func NewService(repo domain.UserRepository, walletRepo domain.WalletRepository, authCfg config.AuthConfig, logger *zap.Logger) domain.AuthService {
	return &service{repo: repo, walletRepo: walletRepo, authCfg: authCfg, logger: logger}
}

func (a *service) Register(dto domain.RegisterDTO) (token string, err error) {
	if dto.Email == "" {
		return "", errors.New("email is required")
	}

	if dto.Password == "" {
		return "", errors.New("password is required")
	}

	existedUser, err := a.repo.GetByEmail(dto.Email)
	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		return "", err
	}
	if existedUser != nil {
		return "", fmt.Errorf(fmt.Sprintf("user with email %s already existed", dto.Email))
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(dto.Password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}

	dto.Password = string(passwordHash)
	user, err := a.repo.Create(dto)
	if err != nil {
		return "", err
	}

	token, err = a.issueToken(user.ID)
	if err != nil {
		return "", err
	}

	_, err = a.walletRepo.CreateWallet(user.ID)
	if err != nil {
		a.logger.Warn("failed to create wallet", zap.Error(err))
	}

	return token, nil
}

func (a *service) Login(dto domain.LoginDTO) (token string, err error) {
	user, err := a.repo.GetByEmail(dto.Email)
	if err != nil {
		return "", errors.New("email or Password is invalid")
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(dto.Password))
	if err != nil {
		return "", errors.New("email or Password is invalid")
	}

	token, err = a.issueToken(user.ID)
	if err != nil {
		return "", err
	}

	return token, nil
}

func (a *service) ValidateToken(tokenString string) (userID int, err error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(a.authCfg.JwtAuthSecret), nil
	})

	if err != nil || !token.Valid {
		return 0, errors.New("invalid token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return 0, errors.New("invalid claims")
	}

	uId, ok := claims["user_id"].(float64)
	if !ok {
		return 0, errors.New("invalid user_id claim")
	}

	return int(uId), nil
}

func (a *service) issueToken(userID int) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": userID,
		"exp":     time.Now().Add(a.authCfg.TokenTTL).Unix(),
	})

	tokenString, err := token.SignedString([]byte(a.authCfg.JwtAuthSecret))
	if err != nil {
		return "", err
	}

	return tokenString, nil
}
