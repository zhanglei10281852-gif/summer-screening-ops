package repository

import (
	"context"
	"database/sql"
	"fmt"
)

func withTransaction(ctx context.Context, db *sql.DB, fn func(*sql.Tx) error) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		_ = tx.Rollback()
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}
	return nil
}

// WithTransaction runs fn inside a single database transaction. If fn returns an
// error the transaction is rolled back; otherwise it is committed. It lets the
// service layer coordinate writes across several repositories atomically.
func WithTransaction(ctx context.Context, db *sql.DB, fn func(*sql.Tx) error) error {
	return withTransaction(ctx, db, fn)
}
func execTransaction(ctx context.Context, db *sql.DB, statements ...string) error {
	return withTransaction(ctx, db, func(tx *sql.Tx) error {
		for _, statement := range statements {
			if _, err := tx.ExecContext(ctx, statement); err != nil {
				return err
			}
		}
		return nil
	})
}
