package peex

type entry[V any] struct {
	id int32

	priority priority

	value V
}
