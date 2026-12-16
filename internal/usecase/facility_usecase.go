package usecase

import (
	"context"
	"strings"

	"laporkampus-backend/internal/domain"
)

type facilityUsecase struct {
	repo domain.FacilityRepository
}

func NewFacilityUsecase(repo domain.FacilityRepository) domain.FacilityUsecase {
	return &facilityUsecase{repo: repo}
}

func (u *facilityUsecase) Create(ctx context.Context, input domain.CreateFacilityInput) (*domain.Facility, error) {
	if strings.TrimSpace(input.Code) == "" || strings.TrimSpace(input.Name) == "" || strings.TrimSpace(input.Building) == "" {
		return nil, domain.ErrInvalidInput
	}

	cond := strings.TrimSpace(input.Condition)
	if cond == "" {
		cond = "baik"
	}

	facility := &domain.Facility{
		Code:      strings.TrimSpace(input.Code),
		Name:      strings.TrimSpace(input.Name),
		Building:  strings.TrimSpace(input.Building),
		Room:      strings.TrimSpace(input.Room),
		Category:  strings.TrimSpace(input.Category),
		Condition: cond,
	}

	if err := u.repo.Create(ctx, facility); err != nil {
		return nil, err
	}
	return facility, nil
}

func (u *facilityUsecase) GetByID(ctx context.Context, id int64) (*domain.Facility, error) {
	if id <= 0 {
		return nil, domain.ErrInvalidInput
	}
	return u.repo.FindByID(ctx, id)
}

func (u *facilityUsecase) List(ctx context.Context) ([]domain.Facility, error) {
	return u.repo.FindAll(ctx)
}

func (u *facilityUsecase) UpdateCondition(ctx context.Context, id int64, condition string) error {
	if id <= 0 {
		return domain.ErrInvalidInput
	}
	switch condition {
	case "baik", "rusak_ringan", "rusak_berat", "dalam_perbaikan":
		return u.repo.UpdateCondition(ctx, id, condition)
	default:
		return domain.ErrInvalidInput
	}
}
