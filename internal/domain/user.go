package domain

import "time"

type User struct {
	ID        int       `json:"id"`
	Email     string    `json:"email"`
	Password  string    `json:"-"`
	CreatedAt time.Time `json:"created_at"`
}

type RegisterDTO struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type LoginDTO struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type UserRepository interface {
	Create(dto RegisterDTO) (*User, error)
	GetByEmail(email string) (*User, error)
}

type AuthService interface {
	Register(dto RegisterDTO) (token string, err error)
	Login(dto LoginDTO) (token string, err error)
	ValidateToken(tokenString string) (userID int, err error)
}
