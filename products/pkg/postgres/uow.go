package postgres

import (
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"
)

type txKey struct{}

type UOW struct {
	db *sqlx.DB
}

func NewUOW(db *sqlx.DB) *UOW {
	return &UOW{db: db}
}

func (u *UOW) Do(ctx context.Context, fn func(context.Context) error) (retErr error) {
	tx, err := u.db.BeginTxx(ctx, nil)
	if err != nil {
		return fmt.Errorf("could not begin transaction: %w", err)
	}

	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback()
			panic(p)
		}
		if retErr != nil {
			_ = tx.Rollback()
		}
	}()

	fnCtx := context.WithValue(ctx, txKey{}, tx)
	if err := fn(fnCtx); err != nil {
		return fmt.Errorf("tx err: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("tx commit err: %w", err)
	}

	return nil
}

func TxFromContext(ctx context.Context, db *sqlx.DB) sqlx.ExtContext {
	if tx, ok := ctx.Value(txKey{}).(*sqlx.Tx); ok {
		return tx
	}
	return db
}
