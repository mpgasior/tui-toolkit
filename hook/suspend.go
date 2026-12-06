package hook

import "os"

type SuspendState struct {
	In, Out *os.File
	Enter   func(func())
}

var SuspendContext = CreateContext[SuspendState](SuspendState{
	In: os.Stdin, Out: os.Stdout,
	Enter: func(f func()) {},
})

type SuspendEnterFunc func(func())

func Suspend(s *Scope) (in, out *os.File, enter SuspendEnterFunc) {
	state := UseContext(s, SuspendContext)
	return state.In, state.Out, state.Enter
}
