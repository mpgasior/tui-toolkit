package loop

import (
	"github.com/mpgasior/tui-toolkit/hook"
	"github.com/mpgasior/tui-toolkit/termio"
)

func ProvideSuspend(s *hook.Scope, term termio.Session) <-chan func() {
	suspend := make(chan func(), 1)
	hook.ProvideContext(s, hook.SuspendContext, hook.SuspendState{
		In: term.In(), Out: term.Out(),
		Enter: func(fn func()) {
			suspend <- fn
		},
	})

	return suspend
}
