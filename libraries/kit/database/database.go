// Package database provides a sqlx-backed Component for kit services.
//
// TODO: move the real Component type from scape-labs/kit; expose WithTx.
package database

import (
	"context"
	"errors"

	"github.com/jmoiron/sqlx"
)

// Component is the lifecycle-aware database handle a kit service uses.
//
// TODO: embed *sqlx.DB and add Config-driven connection pool tuning.
type Component struct {
	DB *sqlx.DB
}

// Open dials the database described by dsn and pings it.
//
// TODO: honour sqlx.Open + db.PingContext(ctx); surface pool stats.
func Open(ctx context.Context, dsn string) (*Component, error) {
	if dsn == "" {
		return nil, errors.New("database: dsn must not be empty")
	}
	_ = ctx
	// TODO: db, err := sqlx.Open("postgres", dsn); ...
	return &Component{}, nil
}

// Close releases the underlying connection pool.
//
// TODO: call c.DB.Close and log any error.
func (c *Component) Close() error {
	return nil
}
