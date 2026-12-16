package postgres

import (
	"context"
	"database/sql"
	"errors"

	"laporkampus-backend/internal/domain"
)

type reportRepository struct {
	db *sql.DB
}

func NewReportRepository(db *sql.DB) domain.ReportRepository {
	return &reportRepository{db: db}
}

func (r *reportRepository) Create(ctx context.Context, rep *domain.Report) error {
	query := `
		INSERT INTO reports (user_id, facility_id, title, description, priority, status)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at, updated_at
	`
	return r.db.QueryRowContext(
		ctx,
		query,
		rep.UserID,
		rep.FacilityID,
		rep.Title,
		rep.Description,
		rep.Priority,
		rep.Status,
	).Scan(&rep.ID, &rep.CreatedAt, &rep.UpdatedAt)
}

func (r *reportRepository) FindByID(ctx context.Context, id int64) (*domain.Report, error) {
	query := `
		SELECT id, user_id, facility_id, title, description, priority, status, created_at, updated_at
		FROM reports
		WHERE id = $1
	`
	var rep domain.Report
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&rep.ID,
		&rep.UserID,
		&rep.FacilityID,
		&rep.Title,
		&rep.Description,
		&rep.Priority,
		&rep.Status,
		&rep.CreatedAt,
		&rep.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &rep, nil
}

func (r *reportRepository) FindAll(ctx context.Context, status string) ([]domain.Report, error) {
	var (
		rows *sql.Rows
		err  error
	)

	if status != "" {
		query := `
			SELECT id, user_id, facility_id, title, description, priority, status, created_at, updated_at
			FROM reports
			WHERE status = $1
			ORDER BY created_at DESC
		`
		rows, err = r.db.QueryContext(ctx, query, status)
	} else {
		query := `
			SELECT id, user_id, facility_id, title, description, priority, status, created_at, updated_at
			FROM reports
			ORDER BY created_at DESC
		`
		rows, err = r.db.QueryContext(ctx, query)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	reports := make([]domain.Report, 0)
	for rows.Next() {
		var rep domain.Report
		if err := rows.Scan(
			&rep.ID,
			&rep.UserID,
			&rep.FacilityID,
			&rep.Title,
			&rep.Description,
			&rep.Priority,
			&rep.Status,
			&rep.CreatedAt,
			&rep.UpdatedAt,
		); err != nil {
			return nil, err
		}
		reports = append(reports, rep)
	}
	return reports, rows.Err()
}

func (r *reportRepository) UpdateStatus(ctx context.Context, id int64, status domain.ReportStatus) error {
	query := `UPDATE reports SET status = $1, updated_at = NOW() WHERE id = $2`
	res, err := r.db.ExecContext(ctx, query, status, id)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *reportRepository) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM reports WHERE id = $1`
	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return domain.ErrNotFound
	}
	return nil
}
