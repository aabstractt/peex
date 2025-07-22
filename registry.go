package peex

import (
	"iter"
	"maps"
	"sync/atomic"
)

type Registry[V any] struct {
	number *atomic.Int32
	values map[int32]V
}

// Store stores a value in the registry and returns the index at which it was stored.
func (r *Registry[V]) Store(v V) int32 {
	id := r.number.Add(1)
	r.values[id] = v

	return id
}

// Remove removes a value from the registry by its index.
func (r *Registry[V]) Remove(index int32) {
	delete(r.values, index)
}

func (r *Registry[V]) All() iter.Seq[V] {
	return maps.Values(r.values)
}

func NewRegistry[V any]() *Registry[V] {
	return &Registry[V]{
		values: make(map[int32]V),
		number: new(atomic.Int32),
	}
}
