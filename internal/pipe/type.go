package pipe

// Pipe is a generic type wrapper around any type T.
type Pipe[T any] struct {
	value T
}
