package repository

import (
	"context"
	"errors"
	"task_atk/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) domain.UserRepository {
	return &repository{pool: pool}
}

func (r *repository) Create(dto domain.RegisterDTO) (*domain.User, error) {
	var user domain.User
	err := r.pool.QueryRow(context.Background(),
		`INSERT INTO users (email, password) VALUES ($1, $2)
			RETURNING id, email, password, created_at`,
		dto.Email, dto.Password,
	).Scan(&user.ID, &user.Email, &user.Password, &user.CreatedAt)

	return &user, err
}

func (r *repository) GetByEmail(email string) (*domain.User, error) {
	var user domain.User
	err := r.pool.QueryRow(context.Background(),
		`SELECT id, email, password, created_at 
			FROM users WHERE email = $1`,
		email,
	).Scan(&user.ID, &user.Email, &user.Password, &user.CreatedAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}

	return &user, err
}
