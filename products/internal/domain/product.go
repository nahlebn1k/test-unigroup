package domain

import (
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type Product struct {
	ID        uuid.UUID
	Name      string
	Price     float64
	CreatedAt time.Time
}

var (
	ErrProductNotFound     = errors.New("product not found")
	ErrProductNameRequired = errors.New("product name is required")
	ErrPriceRequired       = errors.New("price is required")
)

func NewProduct(name string, price float64) (*Product, error) {
	if name == "" {
		return nil, ErrProductNameRequired
	}
	if price <= 0 {
		return nil, ErrPriceRequired
	}
	id, err := uuid.NewV7()
	if err != nil {
		return nil, fmt.Errorf("could not create product's UUID: %w", err)
	}
	return &Product{
		ID:    id,
		Name:  name,
		Price: price,
	}, nil
}
