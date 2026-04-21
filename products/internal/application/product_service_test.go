package application_test

import (
	"context"
	"errors"
	"test-unigroup-products/internal/application"
	"test-unigroup-products/internal/domain"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockProductRepo struct {
	createFn func(ctx context.Context, p *domain.Product) error
	getByID  func(ctx context.Context, id uuid.UUID) (*domain.Product, error)
	getList  func(ctx context.Context, lastID uuid.UUID, limit int) ([]domain.Product, error)
	deleteFn func(ctx context.Context, id uuid.UUID) error
}

func (m *mockProductRepo) Create(ctx context.Context, p *domain.Product) error {
	return m.createFn(ctx, p)
}
func (m *mockProductRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Product, error) {
	return m.getByID(ctx, id)
}
func (m *mockProductRepo) GetList(ctx context.Context, lastID uuid.UUID, limit int) ([]domain.Product, error) {
	return m.getList(ctx, lastID, limit)
}
func (m *mockProductRepo) Delete(ctx context.Context, id uuid.UUID) error {
	return m.deleteFn(ctx, id)
}

type mockEventRepo struct{}

func (m *mockEventRepo) Insert(ctx context.Context, e *domain.Event) error {
	return nil
}
func (m *mockEventRepo) FetchUnprocessed(ctx context.Context, limit int) ([]domain.Event, error) {
	return nil, nil
}
func (m *mockEventRepo) MarkProcessed(ctx context.Context, ids []uuid.UUID) error {
	return nil
}

type mockUOW struct{}

func (m *mockUOW) Do(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

func newService(repo domain.ProductRepository) application.Service {
	return application.NewService(repo, &mockEventRepo{}, &mockUOW{})
}

func TestCreateProduct_Success(t *testing.T) {
	repo := &mockProductRepo{
		createFn: func(_ context.Context, _ *domain.Product) error {
			return nil
		},
	}

	svc := newService(repo)
	p, err := svc.CreateProduct(context.Background(), "Widget", 9.99)

	require.NoError(t, err)
	assert.Equal(t, "Widget", p.Name)
	assert.Equal(t, 9.99, p.Price)
	assert.NotEqual(t, uuid.Nil, p.ID)
}

func TestCreateProduct_EmptyName(t *testing.T) {
	svc := newService(&mockProductRepo{})

	_, err := svc.CreateProduct(context.Background(), "", 9.99)

	assert.ErrorIs(t, err, domain.ErrProductNameRequired)
}

func TestCreateProduct_InvalidPrice(t *testing.T) {
	svc := newService(&mockProductRepo{})

	_, err := svc.CreateProduct(context.Background(), "Widget", -10.25)

	assert.ErrorIs(t, err, domain.ErrPriceRequired)
}

func TestCreateProduct_RepoError(t *testing.T) {
	repoErr := errors.New("db down")
	repo := &mockProductRepo{
		createFn: func(_ context.Context, _ *domain.Product) error {
			return repoErr
		},
	}

	svc := newService(repo)
	_, err := svc.CreateProduct(context.Background(), "Widget", 9.99)

	assert.ErrorIs(t, err, repoErr)
}

func TestGetProductList_Success(t *testing.T) {
	products := []domain.Product{
		{ID: uuid.New(), Name: "A", Price: 1.0},
		{ID: uuid.New(), Name: "B", Price: 2.0},
	}
	repo := &mockProductRepo{
		getList: func(_ context.Context, _ uuid.UUID, _ int) ([]domain.Product, error) {
			return products, nil
		},
	}

	svc := newService(repo)
	result, err := svc.GetProductList(context.Background(), uuid.Nil, 10)

	require.NoError(t, err)
	assert.Len(t, result, 2)
	assert.Equal(t, "A", result[0].Name)
}

func TestGetProductList_RepoError(t *testing.T) {
	repoErr := errors.New("db down")
	repo := &mockProductRepo{
		getList: func(_ context.Context, _ uuid.UUID, _ int) ([]domain.Product, error) {
			return nil, repoErr
		},
	}

	svc := newService(repo)
	_, err := svc.GetProductList(context.Background(), uuid.Nil, 10)

	assert.ErrorIs(t, err, repoErr)
}

func TestDeleteProduct_Success(t *testing.T) {
	id := uuid.New()
	repo := &mockProductRepo{
		getByID: func(_ context.Context, _ uuid.UUID) (*domain.Product, error) {
			return &domain.Product{ID: id, Name: "Widget"}, nil
		},
		deleteFn: func(_ context.Context, _ uuid.UUID) error {
			return nil
		},
	}

	svc := newService(repo)
	err := svc.DeleteProduct(context.Background(), id)

	assert.NoError(t, err)
}

func TestDeleteProduct_NotFound(t *testing.T) {
	repo := &mockProductRepo{
		getByID: func(_ context.Context, _ uuid.UUID) (*domain.Product, error) {
			return nil, domain.ErrProductNotFound
		},
	}

	svc := newService(repo)
	err := svc.DeleteProduct(context.Background(), uuid.New())

	assert.ErrorIs(t, err, domain.ErrProductNotFound)
}
