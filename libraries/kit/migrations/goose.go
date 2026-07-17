// Package migrations runs goose migrations for kit services.
//
// TODO: move real code from scape-labs/kit/migrations.
package migrations

import (
	"context"

	"github.com/jmoiron/sqlx"
)

// Run applies every migration in dir to db.
//
// TODO: forward to goose.Up; refuse to run when any migration is dirty.
func Run(ctx context.Context, db *sqlx.DB, dir string) error {
	_ = ctx
	_ = db
	_ = dir
	return nil
}
