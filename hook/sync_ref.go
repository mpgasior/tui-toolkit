package hook

import "sync"

type SyncRef[T any] struct {
	mu      sync.Mutex
	current T
}

func UseSyncRef[T any](s *Scope, init T) *SyncRef[T] {
	return UseSyncRefFn(s, func() T { return init })
}

func UseSyncRefFn[T any](s *Scope, init func() T) *SyncRef[T] {
	slot := UseRef(s, func() *SyncRef[T] {
		return &SyncRef[T]{current: init()}
	})

	return slot.Current
}

func (s *SyncRef[T]) Load() T {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.current
}

func (s *SyncRef[T]) Store(v T) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.current = v
}

func (s *SyncRef[T]) Swap(v T) T {
	s.mu.Lock()
	defer s.mu.Unlock()
	prev := s.current
	s.current = v
	return prev
}

func (s *SyncRef[T]) Update(fn func(cur T) T) T {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.current = fn(s.current)
	return s.current
}
