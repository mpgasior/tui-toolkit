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

func Ref[T any](s *Scope, init T) T {
	return RefFn(s, func() T { return init })
}

func RefFn[T any](s *Scope, init func() T) T {
	ref := s.refs.NextRef(func() any { return init() })
	return ref.(T)
}
