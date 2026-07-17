// Package store defines a generic entity-store interface for kit services.
//
// TODO: move real Store[T] from scape-labs/kit/store.
package store

import "context"

// ID is a string-typed identifier used across the platform.
//
// TODO: replace with a typed ID generic once Go 1.25 idioms stabilise.
type ID = string

// Store is the minimum surface every kit entity store exposes.
//
// TODO: add List(ctx, ListQuery) ([]T, error) and Update(ctx, ID, T) error.
type Store[T any] interface {
	Get(ctx context.Context, id ID) (T, error)
	Create(ctx context.Context, entity T) (ID, error)
}

// MemoryStore is a non-persistent implementation useful for tests.
//
// TODO: actually implement using sync.Map; cover with tests.
type MemoryStore[T any] struct{}

// Get returns the zero value.
//
// TODO: implement.
func (MemoryStore[T]) Get(_ context.Context, _ ID) (T, error) {
	var zero T
	return zero, nil
}

// Create returns a fake id.
//
// TODO: implement.
func (MemoryStore[T]) Create(_ context.Context, _ T) (ID, error) {
	return "stub", nil
}
