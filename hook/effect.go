package hook

type effectRef struct {
	started bool
	cleanup EffectCleanup
	deps    []any
}

func (ref *effectRef) DepChanged(deps []any) bool {
	if len(ref.deps) != len(deps) {
		return true
	}

	for i := 0; i < len(ref.deps); i += 1 {
		if ref.deps[i] != deps[i] {
			return true
		}
	}

	return false
}

func (ref *effectRef) Cleanup() {
	if ref.cleanup != nil {
		ref.cleanup()
	}
}

type EffectCleanup = func()
type EffectFunc func() EffectCleanup

func UseEffect(s *Scope, fn EffectFunc, deps ...any) {
	ref := UseRef(s, func() *effectRef {
		effectRef := &effectRef{}

		s.OnUnmount(func() {
			effectRef.Cleanup()
		})

		return effectRef
	})

	effectRef := ref.Current

	if effectRef.started && !effectRef.DepChanged(deps) {
		return
	}

	effectRef.Cleanup()

	effectRef.cleanup = fn()
	effectRef.deps = deps
	effectRef.started = true
}
