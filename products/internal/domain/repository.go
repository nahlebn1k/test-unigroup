package domain

import (
	"context"

	"github.com/google/uuid"
)

type ProductRepository interface {
	Create(ctx context.Context, product *Product) error
	GetByID(ctx context.Context, id uuid.UUID) (*Product, error)
	GetList(ctx context.Context, lastID uuid.UUID, limit int) ([]Product, error)
	Delete(ctx context.Context, ID uuid.UUID) error
}

type EventRepository interface {
	Insert(ctx context.Context, event *Event) error
	FetchUnprocessed(ctx context.Context, limit int) ([]Event, error)
	MarkProcessed(ctx context.Context, ids []uuid.UUID) error
}

type Publisher interface {
	Publish(ctx context.Context, event *Event) error
}
