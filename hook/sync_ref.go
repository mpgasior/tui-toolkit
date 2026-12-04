package hook

import "sync"

type SyncRefSlot[T any] struct {
	mu      sync.Mutex
	current T
}

func SyncRef[T any](s *Scope, init T) *SyncRefSlot[T] {
	return SyncRefFn(s, func() T { return init })
}

func SyncRefFn[T any](s *Scope, init func() T) *SyncRefSlot[T] {
	slot := RefFn(s, func() *SyncRefSlot[T] {
		return &SyncRefSlot[T]{current: init()}
	})

	return slot.Current
}

func (s *SyncRefSlot[T]) Load() T {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.current
}

func (s *SyncRefSlot[T]) Store(v T) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.current = v
}

func (s *SyncRefSlot[T]) Swap(v T) T {
	s.mu.Lock()
	defer s.mu.Unlock()
	prev := s.current
	s.current = v
	return prev
}

func (s *SyncRefSlot[T]) Update(fn func(cur T) T) T {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.current = fn(s.current)
	return s.current
}
