package service

import (
	"context"

	"github.com/scape-labs/monorepo/libraries/kit/idgen"
)

// Store is the data-access boundary for flow-ussd.
//
// TODO: define the full set of methods that the service layer needs.
type Store interface {
	Get(ctx context.Context, id idgen.ID) (Entity, error)
	Create(ctx context.Context, e Entity) error
	// TODO: add Update / Delete / List / Query.
}

// Entity is a placeholder for whatever aggregate root flow-ussd owns.
//
// TODO: replace with the real type.
type Entity struct {
	ID idgen.ID
	// TODO: fields.
}
