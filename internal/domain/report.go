package domain

import (
	"context"
	"time"
)

type ReportStatus string

const (
	StatusOpen       ReportStatus = "open"
	StatusInProgress ReportStatus = "in_progress"
	StatusResolved   ReportStatus = "resolved"
	StatusRejected   ReportStatus = "rejected"
)

type Report struct {
	ID          int64        `json:"id"`
	UserID      int64        `json:"user_id"`
	FacilityID  int64        `json:"facility_id"`
	Title       string       `json:"title"`
	Description string       `json:"description"`
	Priority    string       `json:"priority"`
	Status      ReportStatus `json:"status"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
}

type CreateReportInput struct {
	UserID      int64  `json:"user_id"`
	FacilityID  int64  `json:"facility_id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Priority    string `json:"priority"`
}

type UpdateReportStatusInput struct {
	Status ReportStatus `json:"status"`
}

type ReportRepository interface {
	Create(ctx context.Context, report *Report) error
	FindByID(ctx context.Context, id int64) (*Report, error)
	FindAll(ctx context.Context, status string) ([]Report, error)
	UpdateStatus(ctx context.Context, id int64, status ReportStatus) error
	Delete(ctx context.Context, id int64) error
}

type ReportUsecase interface {
	Create(ctx context.Context, input CreateReportInput) (*Report, error)
	GetByID(ctx context.Context, id int64) (*Report, error)
	List(ctx context.Context, status string) ([]Report, error)
	UpdateStatus(ctx context.Context, id int64, input UpdateReportStatusInput) error
	Delete(ctx context.Context, id int64) error
}
