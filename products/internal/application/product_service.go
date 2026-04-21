package application

import (
	"context"
	"test-unigroup-products/internal/domain"

	"github.com/google/uuid"
)

type Service interface {
	CreateProduct(ctx context.Context, name string, price float64) (*domain.Product, error)
	GetProductList(ctx context.Context, lastID uuid.UUID, limit int) ([]domain.Product, error)
	DeleteProduct(ctx context.Context, id uuid.UUID) error
}

type uow interface {
	Do(ctx context.Context, fn func(context.Context) error) error
}

type service struct {
	repo   domain.ProductRepository
	events domain.EventRepository
	uow    uow
}

func NewService(repo domain.ProductRepository, events domain.EventRepository, uow uow) Service {
	return &service{
		repo:   repo,
		events: events,
		uow:    uow,
	}
}

func (s *service) CreateProduct(ctx context.Context, name string, price float64) (*domain.Product, error) {
	product, err := domain.NewProduct(name, price)
	if err != nil {
		return nil, err
	}

	err = s.uow.Do(ctx, func(ctx context.Context) error {
		if err := s.repo.Create(ctx, product); err != nil {
			return err
		}
		event := domain.NewEvent(domain.ProductCreatedEvent, product)
		return s.events.Insert(ctx, event)
	})
	if err != nil {
		return nil, err
	}

	return product, nil
}

func (s *service) GetProductList(ctx context.Context, lastID uuid.UUID, limit int) ([]domain.Product, error) {
	products, err := s.repo.GetList(ctx, lastID, limit)
	if err != nil {
		return nil, err
	}
	return products, nil
}

func (s *service) DeleteProduct(ctx context.Context, id uuid.UUID) error {
	return s.uow.Do(ctx, func(ctx context.Context) error {
		product, err := s.repo.GetByID(ctx, id)
		if err != nil {
			return err
		}

		if err := s.repo.Delete(ctx, id); err != nil {
			return err
		}
		event := domain.NewEvent(domain.ProductDeletedEvent, product)
		return s.events.Insert(ctx, event)
	})
}
