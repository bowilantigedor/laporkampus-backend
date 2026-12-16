package domain

import (
	"context"
	"time"
)

type Facility struct {
	ID        int64     `json:"id"`
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	Building  string    `json:"building"`
	Room      string    `json:"room"`
	Category  string    `json:"category"`
	Condition string    `json:"condition"`
	CreatedAt time.Time `json:"created_at"`
}

type CreateFacilityInput struct {
	Code      string `json:"code"`
	Name      string `json:"name"`
	Building  string `json:"building"`
	Room      string `json:"room"`
	Category  string `json:"category"`
	Condition string `json:"condition"`
}

type FacilityRepository interface {
	Create(ctx context.Context, facility *Facility) error
	FindByID(ctx context.Context, id int64) (*Facility, error)
	FindAll(ctx context.Context) ([]Facility, error)
	UpdateCondition(ctx context.Context, id int64, condition string) error
}

type FacilityUsecase interface {
	Create(ctx context.Context, input CreateFacilityInput) (*Facility, error)
	GetByID(ctx context.Context, id int64) (*Facility, error)
	List(ctx context.Context) ([]Facility, error)
	UpdateCondition(ctx context.Context, id int64, condition string) error
}
