package domain

import (
	"context"
	"time"
)

type RepairLog struct {
	ID           int64     `json:"id"`
	ReportID     int64     `json:"report_id"`
	TechnicianID int64     `json:"technician_id"`
	ActionNote   string    `json:"action_note"`
	CostEstimate int64     `json:"cost_estimate"`
	LoggedAt     time.Time `json:"logged_at"`
}

type CreateRepairLogInput struct {
	ReportID     int64  `json:"report_id"`
	TechnicianID int64  `json:"technician_id"`
	ActionNote   string `json:"action_note"`
	CostEstimate int64  `json:"cost_estimate"`
}

type RepairLogRepository interface {
	Create(ctx context.Context, log *RepairLog) error
	FindByReportID(ctx context.Context, reportID int64) ([]RepairLog, error)
}

type RepairLogUsecase interface {
	AddLog(ctx context.Context, input CreateRepairLogInput) (*RepairLog, error)
	GetByReportID(ctx context.Context, reportID int64) ([]RepairLog, error)
}
