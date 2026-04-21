package outbox

import (
	"context"
	"fmt"
	"log"
	"test-unigroup-products/internal/domain"
	"time"

	"github.com/google/uuid"
)

type uow interface {
	Do(ctx context.Context, f func(ctx context.Context) error) error
}

type Poller struct {
	events    domain.EventRepository
	publisher domain.Publisher
	uow       uow
	interval  time.Duration
	batchSize int
}

func NewPoller(events domain.EventRepository, publisher domain.Publisher, uow uow, interval time.Duration, batchSize int) *Poller {
	return &Poller{
		events:    events,
		publisher: publisher,
		uow:       uow,
		interval:  interval,
		batchSize: batchSize,
	}
}

func (p *Poller) Run(ctx context.Context) {
	ticker := time.NewTicker(p.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := p.poll(ctx); err != nil {
				log.Println("Poller error:", err)
			}
		}
	}
}

func (p *Poller) poll(ctx context.Context) error {
	fetchCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	var events []domain.Event
	err := p.uow.Do(fetchCtx, func(ctx context.Context) error {
		var fetchErr error
		events, fetchErr = p.events.FetchUnprocessed(ctx, p.batchSize)
		return fetchErr
	})
	if err != nil {
		return fmt.Errorf("fetch unprocessed events: %w", err)
	}
	if len(events) == 0 {
		return nil
	}

	ids := make([]uuid.UUID, 0, len(events))
	for i := range events {
		if err := p.publisher.Publish(ctx, &events[i]); err != nil {
			log.Printf("publish event %s: %v", events[i].ID, err)
			break
		}
		ids = append(ids, events[i].ID)
	}
	if len(ids) == 0 {
		return nil
	}

	markCtx, markCancel := context.WithTimeout(ctx, 5*time.Second)
	defer markCancel()
	return p.events.MarkProcessed(markCtx, ids)
}
