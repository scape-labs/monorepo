package database

import (
	"context"

	"github.com/jmoiron/sqlx"
)

// Migrate applies every `*.sql` file in dir to the given database in order.
//
// TODO: wire up goose.Up; refuse to run if any migration has a dirty state.
func Migrate(ctx context.Context, db *sqlx.DB, dir string) error {
	_ = ctx
	_ = db
	_ = dir
	// TODO: goose.SetBaseFS(...); goose.Up(db.DB, dir)
	return nil
}
