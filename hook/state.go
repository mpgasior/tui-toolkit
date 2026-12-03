package hook

import (
	"sync"
)

type stateRef struct {
	mu  sync.Mutex
	val any
}

type SetStateFunc[T any] func(T) T

func SetState[T any](fn func(SetStateFunc[T]), val T) {
	fn(func(T) T {
		return val
	})
}

func State[T any](s *Scope, init T) (state T, setState func(SetStateFunc[T])) {
	return StateFn(s, func() T { return init })
}

func StateFn[T any](s *Scope, init func() T) (state T, setState func(SetStateFunc[T])) {
	ref := RefFn(s, func() *stateRef {
		val := init()
		return &stateRef{val: val}
	})

	set := func(fn SetStateFunc[T]) {
		ref.mu.Lock()
		defer ref.mu.Unlock()

		ref.val = fn(ref.val.(T))
		s.schedule()
	}

	return ref.val.(T), set
}
