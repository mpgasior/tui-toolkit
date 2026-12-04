package hook

type refs struct {
	refs   []any
	cursor int
}

func (s *refs) Reset() {
	s.cursor = 0
}

func (s *refs) NextRef(init func() any) any {
	if len(s.refs) <= s.cursor {
		ref := init()
		s.refs = append(s.refs, ref)
	}

	slot := s.refs[s.cursor]
	s.cursor += 1

	return slot
}

type RefSlot[T any] struct {
	Current T
}

func Ref[T any](s *Scope, init T) *RefSlot[T] {
	return RefFn(s, func() T { return init })
}

func RefFn[T any](s *Scope, init func() T) *RefSlot[T] {
	ref := s.refs.NextRef(func() any {
		return &RefSlot[T]{Current: init()}
	})

	return ref.(*RefSlot[T])
}
