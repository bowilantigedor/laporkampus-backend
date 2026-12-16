package usecase

import (
	"context"
	"strings"

	"laporkampus-backend/internal/domain"
)

type reportUsecase struct {
	reportRepo   domain.ReportRepository
	userRepo     domain.UserRepository
	facilityRepo domain.FacilityRepository
}

func NewReportUsecase(
	reportRepo domain.ReportRepository,
	userRepo domain.UserRepository,
	facilityRepo domain.FacilityRepository,
) domain.ReportUsecase {
	return &reportUsecase{
		reportRepo:   reportRepo,
		userRepo:     userRepo,
		facilityRepo: facilityRepo,
	}
}

func (u *reportUsecase) Create(ctx context.Context, input domain.CreateReportInput) (*domain.Report, error) {
	if input.UserID <= 0 || input.FacilityID <= 0 || strings.TrimSpace(input.Title) == "" || strings.TrimSpace(input.Description) == "" {
		return nil, domain.ErrInvalidInput
	}

	if _, err := u.userRepo.FindByID(ctx, input.UserID); err != nil {
		return nil, err
	}
	if _, err := u.facilityRepo.FindByID(ctx, input.FacilityID); err != nil {
		return nil, err
	}

	priority := strings.TrimSpace(input.Priority)
	if priority == "" {
		priority = "medium"
	}

	report := &domain.Report{
		UserID:      input.UserID,
		FacilityID:  input.FacilityID,
		Title:       strings.TrimSpace(input.Title),
		Description: strings.TrimSpace(input.Description),
		Priority:    priority,
		Status:      domain.StatusOpen,
	}

	if err := u.reportRepo.Create(ctx, report); err != nil {
		return nil, err
	}
	return report, nil
}

func (u *reportUsecase) GetByID(ctx context.Context, id int64) (*domain.Report, error) {
	if id <= 0 {
		return nil, domain.ErrInvalidInput
	}
	return u.reportRepo.FindByID(ctx, id)
}

func (u *reportUsecase) List(ctx context.Context, status string) ([]domain.Report, error) {
	return u.reportRepo.FindAll(ctx, strings.TrimSpace(status))
}

func (u *reportUsecase) UpdateStatus(ctx context.Context, id int64, input domain.UpdateReportStatusInput) error {
	if id <= 0 {
		return domain.ErrInvalidInput
	}
	switch input.Status {
	case domain.StatusOpen, domain.StatusInProgress, domain.StatusResolved, domain.StatusRejected:
		return u.reportRepo.UpdateStatus(ctx, id, input.Status)
	default:
		return domain.ErrInvalidInput
	}
}

func (u *reportUsecase) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return domain.ErrInvalidInput
	}
	return u.reportRepo.Delete(ctx, id)
}
