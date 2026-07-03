package repository

import (
	"MoneyFlow/internal/database"
	"MoneyFlow/internal/domain"
	"context"
	"fmt"

	"github.com/jackc/pgx/v5" // pgx v5 kullanıyorsan
)

type userRepo struct{}

func NewUserRepository() domain.UserRepository {
	return &userRepo{}
}

func (r *userRepo) Create(ctx context.Context, u *domain.User) error {
	_, err := database.DB.Exec(ctx,
		"INSERT INTO users (name, email, password) VALUES ($1, $2, $3)",
		u.Name, u.Email, u.Password)

	if err != nil {
		return fmt.Errorf("User creation error: %w", err)
	}
	return nil
}

func (r *userRepo) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	u := &domain.User{}
	err := database.DB.QueryRow(ctx, "SELECT id, name, email, password FROM users WHERE email=$1", email).
		Scan(&u.ID, &u.Name, &u.Email, &u.Password)

	if err != nil {
		// pgx'te kayıt bulunamadığında dönen hata pgx.ErrNoRows'tur
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("Email not found (%s): %w", email, domain.ErrNotFound)
		}
		// Diğer veritabanı hataları
		return nil, fmt.Errorf("Email query error: %w", err)
	}

	return u, nil
}
