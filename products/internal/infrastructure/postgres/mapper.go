package postgres

import (
	"encoding/json"
	"fmt"
	"test-unigroup-products/internal/domain"

	"github.com/google/uuid"
)

func toProductModel(d *domain.Product) *ProductModel {
	return &ProductModel{
		ID:        d.ID,
		Name:      d.Name,
		Price:     d.Price,
		CreatedAt: d.CreatedAt,
	}
}

func toProductDomain(m *ProductModel) *domain.Product {
	return &domain.Product{
		ID:        m.ID,
		Name:      m.Name,
		Price:     m.Price,
		CreatedAt: m.CreatedAt,
	}
}

type eventPayload struct {
	ProductID uuid.UUID `json:"product_id"`
	Name      string    `json:"name"`
}

func toEventModel(d *domain.Event) (*EventModel, error) {
	payload, err := json.Marshal(eventPayload{
		ProductID: d.ProductID,
		Name:      d.Name,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to marshal event payload: %w", err)
	}

	return &EventModel{
		ID:        d.ID,
		EventType: string(d.EventType),
		Payload:   payload,
		CreatedAt: d.CreatedAt,
	}, nil
}

func toEventDomain(m *EventModel) (*domain.Event, error) {
	var p eventPayload
	if err := json.Unmarshal(m.Payload, &p); err != nil {
		return nil, fmt.Errorf("failed to unmarshal event payload: %w", err)
	}

	return &domain.Event{
		ID:        m.ID,
		EventType: domain.EventType(m.EventType),
		CreatedAt: m.CreatedAt,
		ProductID: p.ProductID,
		Name:      p.Name,
	}, nil
}
