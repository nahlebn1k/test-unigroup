package application

import (
	"context"
	"test-unigroup-products/internal/domain"
	"time"

	"github.com/google/uuid"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

type metricsService struct {
	next          Service
	createTotal   *prometheus.CounterVec
	deleteTotal   *prometheus.CounterVec
	createLatency prometheus.Histogram
	deleteLatency prometheus.Histogram
}

func NewMetricsService(next Service) Service {
	return &metricsService{
		next: next,
		createTotal: promauto.NewCounterVec(prometheus.CounterOpts{
			Name: "products_created_total",
			Help: "Total number of product create attempts",
		}, []string{"status"}),
		deleteTotal: promauto.NewCounterVec(prometheus.CounterOpts{
			Name: "products_deleted_total",
			Help: "Total number of product delete attempts",
		}, []string{"status"}),
		createLatency: promauto.NewHistogram(prometheus.HistogramOpts{
			Name:    "products_create_duration_seconds",
			Buckets: prometheus.DefBuckets,
		}),
		deleteLatency: promauto.NewHistogram(prometheus.HistogramOpts{
			Name:    "product_delete_duration_seconds",
			Buckets: prometheus.DefBuckets,
		}),
	}
}

func (m *metricsService) CreateProduct(ctx context.Context, name string, price float64) (*domain.Product, error) {
	start := time.Now()
	p, err := m.next.CreateProduct(ctx, name, price)
	m.createLatency.Observe(time.Since(start).Seconds())
	if err != nil {
		m.createTotal.WithLabelValues("error").Inc()
	} else {
		m.createTotal.WithLabelValues("success").Inc()
	}
	return p, err
}

func (m *metricsService) DeleteProduct(ctx context.Context, id uuid.UUID) error {
	start := time.Now()
	err := m.next.DeleteProduct(ctx, id)
	m.deleteLatency.Observe(time.Since(start).Seconds())
	if err != nil {
		m.deleteTotal.WithLabelValues("error").Inc()
	} else {
		m.deleteTotal.WithLabelValues("success").Inc()
	}
	return err
}

func (m *metricsService) GetProductList(ctx context.Context, lastID uuid.UUID, limit int) ([]domain.Product, error) {
	return m.next.GetProductList(ctx, lastID, limit)
}
