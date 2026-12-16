package focus

import "github.com/mpgasior/tui-toolkit/hook"

type State struct {
	target *hook.Scope
}

func (st *State) Set(s *hook.Scope) {
	st.target = s
}

func (st *State) Target() *hook.Scope {
	return st.target
}

var ctx = hook.CreateContext(&State{})

func Provide(s *hook.Scope) *State {
	st := &State{target: s}
	hook.ProvideContext(s, ctx, st)
	return st
}

func UseContext(s *hook.Scope) *State {
	return hook.UseContext(s, ctx)
}
