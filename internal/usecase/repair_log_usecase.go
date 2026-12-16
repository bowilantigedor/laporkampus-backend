package usecase

import (
	"context"
	"strings"

	"laporkampus-backend/internal/domain"
)

type repairLogUsecase struct {
	logRepo    domain.RepairLogRepository
	reportRepo domain.ReportRepository
	userRepo   domain.UserRepository
}

func NewRepairLogUsecase(
	logRepo domain.RepairLogRepository,
	reportRepo domain.ReportRepository,
	userRepo domain.UserRepository,
) domain.RepairLogUsecase {
	return &repairLogUsecase{
		logRepo:    logRepo,
		reportRepo: reportRepo,
		userRepo:   userRepo,
	}
}

func (u *repairLogUsecase) AddLog(ctx context.Context, input domain.CreateRepairLogInput) (*domain.RepairLog, error) {
	if input.ReportID <= 0 || input.TechnicianID <= 0 || strings.TrimSpace(input.ActionNote) == "" || input.CostEstimate < 0 {
		return nil, domain.ErrInvalidInput
	}

	if _, err := u.reportRepo.FindByID(ctx, input.ReportID); err != nil {
		return nil, err
	}
	if _, err := u.userRepo.FindByID(ctx, input.TechnicianID); err != nil {
		return nil, err
	}

	entry := &domain.RepairLog{
		ReportID:     input.ReportID,
		TechnicianID: input.TechnicianID,
		ActionNote:   strings.TrimSpace(input.ActionNote),
		CostEstimate: input.CostEstimate,
	}

	if err := u.logRepo.Create(ctx, entry); err != nil {
		return nil, err
	}
	return entry, nil
}

func (u *repairLogUsecase) GetByReportID(ctx context.Context, reportID int64) ([]domain.RepairLog, error) {
	if reportID <= 0 {
		return nil, domain.ErrInvalidInput
	}
	return u.logRepo.FindByReportID(ctx, reportID)
}
