package quit

import (
	"github.com/mpgasior/tui-toolkit/emitter"
	"github.com/mpgasior/tui-toolkit/hook"
)

type Action struct{}

func Use(s *hook.Scope) func() {
	return func() {
		emitter.Emit(s, Action{})
	}
}
