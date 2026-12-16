package domain

import "errors"

var (
	ErrNotFound     = errors.New("data tidak ditemukan")
	ErrInvalidInput = errors.New("input tidak valid")
	ErrConflict     = errors.New("data sudah terdaftar")
	ErrForbidden    = errors.New("akses ditolak")
)
