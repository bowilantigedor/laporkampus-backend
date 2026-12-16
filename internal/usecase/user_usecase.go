package usecase

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"

	"laporkampus-backend/internal/domain"
)

type userUsecase struct {
	repo domain.UserRepository
}

func NewUserUsecase(repo domain.UserRepository) domain.UserUsecase {
	return &userUsecase{repo: repo}
}

func (u *userUsecase) Register(ctx context.Context, input domain.CreateUserInput) (*domain.User, error) {
	name := strings.TrimSpace(input.Name)
	email := strings.ToLower(strings.TrimSpace(input.Email))
	if name == "" || email == "" || len(input.Password) < 6 {
		return nil, domain.ErrInvalidInput
	}

	existing, err := u.repo.FindByEmail(ctx, email)
	if err == nil && existing != nil {
		return nil, domain.ErrConflict
	}
	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		return nil, err
	}

	role := input.Role
	if role == "" {
		role = domain.RoleMahasiswa
	}
	if role != domain.RoleMahasiswa && role != domain.RoleTeknisi && role != domain.RoleAdmin {
		return nil, domain.ErrInvalidInput
	}

	sum := sha256.Sum256([]byte(input.Password))
	user := &domain.User{
		Name:         name,
		Email:        email,
		PasswordHash: hex.EncodeToString(sum[:]),
		Role:         role,
	}

	if err := u.repo.Create(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}

func (u *userUsecase) GetByID(ctx context.Context, id int64) (*domain.User, error) {
	if id <= 0 {
		return nil, domain.ErrInvalidInput
	}
	return u.repo.FindByID(ctx, id)
}

func (u *userUsecase) List(ctx context.Context) ([]domain.User, error) {
	return u.repo.FindAll(ctx)
}
