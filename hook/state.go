package hook

type State[T any] struct {
	slot   *SyncRef[T]
	notify func()
}

func UseState[T any](s *Scope, init T) *State[T] {
	return UseStateFn(s, func() T { return init })
}

func UseStateFn[T any](s *Scope, init func() T) *State[T] {
	ref := UseSyncRefFn(s, init)

	return &State[T]{
		slot:   ref,
		notify: s.notify,
	}
}

func (sr *State[T]) Get() T {
	return sr.slot.Load()
}

func (sr *State[T]) Set(val T) {
	sr.slot.Store(val)
	sr.notify()
}

func (sr *State[T]) Update(fn func(prev T) T) {
	sr.slot.Update(fn)
	sr.notify()
}
