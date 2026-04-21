package domain

import (
	"time"

	"github.com/google/uuid"
)

type EventType string

const (
	ProductCreatedEvent EventType = "ProductCreated"
	ProductDeletedEvent EventType = "ProductDeleted"
)

type Event struct {
	ID        uuid.UUID
	EventType EventType
	CreatedAt time.Time
	ProductID uuid.UUID
	Name      string
}

func NewEvent(eventType EventType, product *Product) *Event {
	id := uuid.New()
	return &Event{
		ID:        id,
		EventType: eventType,
		ProductID: product.ID,
		Name:      product.Name,
	}
}
