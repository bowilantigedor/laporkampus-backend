package postgres

import (
	"context"
	"database/sql"

	"laporkampus-backend/internal/domain"
)

type repairLogRepository struct {
	db *sql.DB
}

func NewRepairLogRepository(db *sql.DB) domain.RepairLogRepository {
	return &repairLogRepository{db: db}
}

func (r *repairLogRepository) Create(ctx context.Context, entry *domain.RepairLog) error {
	query := `
		INSERT INTO repair_logs (report_id, technician_id, action_note, cost_estimate)
		VALUES ($1, $2, $3, $4)
		RETURNING id, logged_at
	`
	return r.db.QueryRowContext(
		ctx,
		query,
		entry.ReportID,
		entry.TechnicianID,
		entry.ActionNote,
		entry.CostEstimate,
	).Scan(&entry.ID, &entry.LoggedAt)
}

func (r *repairLogRepository) FindByReportID(ctx context.Context, reportID int64) ([]domain.RepairLog, error) {
	query := `
		SELECT id, report_id, technician_id, action_note, cost_estimate, logged_at
		FROM repair_logs
		WHERE report_id = $1
		ORDER BY logged_at DESC
	`
	rows, err := r.db.QueryContext(ctx, query, reportID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	logs := make([]domain.RepairLog, 0)
	for rows.Next() {
		var entry domain.RepairLog
		if err := rows.Scan(
			&entry.ID,
			&entry.ReportID,
			&entry.TechnicianID,
			&entry.ActionNote,
			&entry.CostEstimate,
			&entry.LoggedAt,
		); err != nil {
			return nil, err
		}
		logs = append(logs, entry)
	}
	return logs, rows.Err()
}
