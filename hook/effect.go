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

func Effect(s *Scope, fn EffectFunc, deps ...any) {
	ref := RefFn(s, func() *effectRef {
		return &effectRef{}
	})

	if ref.started && !ref.DepChanged(deps) {
		return
	}

	if ref.cleanup != nil {
		ref.cleanup()
	}

	ref.cleanup = fn()
	ref.deps = deps
	ref.started = true
}
