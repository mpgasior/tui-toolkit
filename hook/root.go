package hook

type NotifyFunc func()

func Root(fn NotifyFunc) *Scope {
	s := NewScope(nil)

	s.notify = fn
	ProvideContext(s, focusContext, &focusState{target: s})

	return s
}
