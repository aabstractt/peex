package peex

import (
	"iter"
	"slices"
	"sync/atomic"
)

type Registry[V any] struct {
	entries map[int32]entry[V]

	number *atomic.Int32
}

// Store stores a value in the registry and returns the index at which it was stored.
func (r *Registry[V]) Store(v V, priority Priority) int32 {
	id := r.number.Add(1)
	r.entries[id] = entry[V]{
		id:       id,
		priority: priority,
		value:    v,
	}

	return id
}

// Remove removes a value from the registry by its index.
func (r *Registry[V]) Remove(index int32) {
	delete(r.entries, index)
}

func (r *Registry[V]) All() iter.Seq[V] {
	// Order the entries by priority (lowest to highest).
	return func(yield func(V) bool) {
		if len(r.entries) == 0 {
			return // No entries to yield.
		}

		// Convert map to slice for sorting.
		entries := make([]entry[V], 0, len(r.entries))
		for _, e := range r.entries {
			entries = append(entries, e)
		}

		slices.SortStableFunc(entries, func(a, b entry[V]) int {
			return int(a.priority - b.priority) // Ordering from lowest to highest priority.
		})

		for _, e := range entries {
			if !yield(e.value) {
				break
			}
		}
	}
}

func NewRegistry[V any]() *Registry[V] {
	return &Registry[V]{
		entries: make(map[int32]entry[V]),
		number:  new(atomic.Int32),
	}
}
