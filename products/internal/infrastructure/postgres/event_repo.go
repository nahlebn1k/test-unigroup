package postgres

import (
	"context"
	"fmt"
	"test-unigroup-products/internal/domain"
	"test-unigroup-products/pkg/postgres"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
)

type eventRepo struct {
	db *sqlx.DB
}

func NewEventRepo(db *sqlx.DB) domain.EventRepository {
	return &eventRepo{db: db}
}

const (
	insertOutboxSQL           = `INSERT INTO outbox (id, event_type, payload) VALUES (:id, :event_type, :payload)`
	fetchUnprocessedEventsSQL = `SELECT id, event_type, payload, created_at FROM outbox WHERE processed_at is NULL ORDER BY created_at ASC LIMIT $1 FOR UPDATE SKIP LOCKED`
	markProcessedSQL          = `UPDATE outbox SET processed_at = NOW() WHERE id = ANY($1)`
)

func (r *eventRepo) conn(ctx context.Context) sqlx.ExtContext {
	return postgres.TxFromContext(ctx, r.db)
}

func (r *eventRepo) Insert(ctx context.Context, event *domain.Event) error {
	m, err := toEventModel(event)
	if err != nil {
		return fmt.Errorf("map event: %w", err)
	}
	if _, err = sqlx.NamedExecContext(ctx, r.conn(ctx), insertOutboxSQL, m); err != nil {
		return fmt.Errorf("insert event in outbox: %w", err)
	}
	return nil
}

func (r *eventRepo) FetchUnprocessed(ctx context.Context, limit int) ([]domain.Event, error) {
	var models []EventModel
	if err := sqlx.SelectContext(ctx, r.conn(ctx), &models, fetchUnprocessedEventsSQL, limit); err != nil {
		return nil, fmt.Errorf("fetch unprocessed events: %w", err)
	}

	events := make([]domain.Event, len(models))
	for i := range models {
		e, err := toEventDomain(&models[i])
		if err != nil {
			return nil, fmt.Errorf("map event %s: %w", models[i].ID, err)
		}
		events[i] = *e
	}
	return events, nil
}

func (r *eventRepo) MarkProcessed(ctx context.Context, ids []uuid.UUID) error {
	if len(ids) == 0 {
		return nil
	}
	if _, err := r.conn(ctx).ExecContext(ctx, markProcessedSQL, pq.Array(ids)); err != nil {
		return fmt.Errorf("mark processed events: %w", err)
	}
	return nil
}
