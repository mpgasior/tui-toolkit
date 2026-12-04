package hook

type StateRef[T any] struct {
	slot   *SyncRefSlot[T]
	notify func()
}

func State[T any](s *Scope, init T) *StateRef[T] {
	return StateFn(s, func() T { return init })
}

func StateFn[T any](s *Scope, init func() T) *StateRef[T] {
	ref := SyncRefFn(s, init)

	return &StateRef[T]{
		slot:   ref,
		notify: s.schedule,
	}
}

func (sr *StateRef[T]) Get() T {
	return sr.slot.Load()
}

func (sr *StateRef[T]) Set(val T) {
	sr.slot.Store(val)
	sr.notify()
}

func (sr *StateRef[T]) Update(fn func(prev T) T) {
	sr.slot.Update(fn)
	sr.notify()
}
