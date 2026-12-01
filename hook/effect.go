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

type effectRefs struct {
	refs   []*effectRef
	cursor int
}

func (s *effectRefs) Reset() {
	s.cursor = 0
}

func (s *effectRefs) NextRef() *effectRef {
	if len(s.refs) <= s.cursor {
		ref := &effectRef{}
		s.refs = append(s.refs, ref)
	}

	slot := s.refs[s.cursor]
	s.cursor += 1

	return slot
}

type EffectCleanup = func()
type EffectFunc func() EffectCleanup

func Effect(s *Scope, fn EffectFunc, deps ...any) {
	ref := s.effectRefs.NextRef()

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
