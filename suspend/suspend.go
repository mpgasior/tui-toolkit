package suspend

import (
	"os"

	"github.com/mpgasior/tui-toolkit/emitter"
	"github.com/mpgasior/tui-toolkit/hook"
)

type Func func(in, out *os.File) func()

func Use(s *hook.Scope) func(Func) {
	return func(sf Func) {
		emitter.Emit(s, sf)
	}
}
