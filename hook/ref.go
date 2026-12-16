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

type Ref[T any] struct {
	Current T
}

func UseRef[T any](s *Scope, init func() T) *Ref[T] {
	ref := s.refs.NextRef(func() any {
		return &Ref[T]{Current: init()}
	})

	return ref.(*Ref[T])
}
