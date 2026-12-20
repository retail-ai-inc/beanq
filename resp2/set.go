package resp2

type set[T comparable] map[T]struct{}

func (values set[T]) Has(value T) bool {
	_, exists := values[value]
	return exists
}

func (values set[T]) Add(value T) {
	values[value] = struct{}{}
}
