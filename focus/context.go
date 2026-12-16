package focus

import "github.com/mpgasior/tui-toolkit/hook"

type Context struct {
	Focused    bool
	Focus      func()
	FocusChild func(id string)
}

func Use(s *hook.Scope) Context {
	st := UseContext(s)
	s.OnUnmount(func() {
		if st != nil && s == st.Target() {
			st.Set(s.Parent())
		}
	})

	return Context{
		Focused: st != nil && st.Target() == s,
		Focus: func() {
			if st != nil {
				st.Set(s)
			}
		},
		FocusChild: func(id string) {
			if cs, ok := s.Child(id); ok && st != nil {
				st.Set(cs)
			}
		},
	}
}

func Child(s *hook.Scope, id string) {
	st := UseContext(s)
	if st == nil {
		return
	}

	if cs, ok := s.Child(id); ok {
		st.Set(cs)
	}
}
