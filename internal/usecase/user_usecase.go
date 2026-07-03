package usecase

import (
	"MoneyFlow/internal/domain"
	"MoneyFlow/pkg/auth" // auth paketimizi içe aktarıyoruz
	"context"
	"errors"
)

type userUsecase struct {
	repo domain.UserRepository
}

func NewUserUsecase(r domain.UserRepository) domain.UserUsecase {
	return &userUsecase{repo: r}
}

func (u *userUsecase) Register(ctx context.Context, user *domain.User) error {
	// Şifreyi pkg/auth üzerinden hashle
	hashedPassword, err := auth.HashPassword(user.Password)
	if err != nil {
		return err
	}
	user.Password = hashedPassword

	return u.repo.Create(ctx, user)
}

func (u *userUsecase) Login(ctx context.Context, email, password string) (string, error) {
	// 1. Kullanıcıyı veritabanından bul
	user, err := u.repo.GetByEmail(ctx, email)
	if err != nil {
		return "", err
	}

	// 2. Şifreyi pkg/auth üzerinden kontrol et
	if !auth.CheckPasswordHash(password, user.Password) {
		return "", errors.New("invalid email or password")
	}

	// 3. Başarılı ise JWT Token üret ve dön
	token, err := auth.GenerateToken(user.ID)
	if err != nil {
		return "", err
	}

	return token, nil
}
