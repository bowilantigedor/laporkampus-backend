package postgres

import (
	"context"
	"database/sql"
	"errors"

	"laporkampus-backend/internal/domain"
)

type facilityRepository struct {
	db *sql.DB
}

func NewFacilityRepository(db *sql.DB) domain.FacilityRepository {
	return &facilityRepository{db: db}
}

func (r *facilityRepository) Create(ctx context.Context, f *domain.Facility) error {
	query := `
		INSERT INTO facilities (code, name, building, room, category, condition)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at
	`
	return r.db.QueryRowContext(ctx, query, f.Code, f.Name, f.Building, f.Room, f.Category, f.Condition).
		Scan(&f.ID, &f.CreatedAt)
}

func (r *facilityRepository) FindByID(ctx context.Context, id int64) (*domain.Facility, error) {
	query := `SELECT id, code, name, building, room, category, condition, created_at FROM facilities WHERE id = $1`
	var f domain.Facility
	err := r.db.QueryRowContext(ctx, query, id).
		Scan(&f.ID, &f.Code, &f.Name, &f.Building, &f.Room, &f.Category, &f.Condition, &f.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &f, nil
}

func (r *facilityRepository) FindAll(ctx context.Context) ([]domain.Facility, error) {
	query := `SELECT id, code, name, building, room, category, condition, created_at FROM facilities ORDER BY id DESC`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	facilities := make([]domain.Facility, 0)
	for rows.Next() {
		var f domain.Facility
		if err := rows.Scan(&f.ID, &f.Code, &f.Name, &f.Building, &f.Room, &f.Category, &f.Condition, &f.CreatedAt); err != nil {
			return nil, err
		}
		facilities = append(facilities, f)
	}
	return facilities, rows.Err()
}

func (r *facilityRepository) UpdateCondition(ctx context.Context, id int64, condition string) error {
	query := `UPDATE facilities SET condition = $1 WHERE id = $2`
	res, err := r.db.ExecContext(ctx, query, condition, id)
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
