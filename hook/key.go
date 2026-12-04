package hook

import (
	"github.com/mpgasior/tui-toolkit/event"
)

type KeyEvent struct {
	event.Key
	stopped bool
}

func (ke *KeyEvent) StopPropagation() {
	ke.stopped = true
}

func (ke *KeyEvent) Stopped() bool {
	return ke.stopped
}

type KeyHandler = func(e *KeyEvent)

func OnKey(s *Scope, fn KeyHandler) {
	s.keyHandlers = append(s.keyHandlers, fn)
}

func DispatchKey(s *Scope, e *KeyEvent) {
	state := useFocus(s)

	for cur := state.target; cur != nil; cur = cur.parent {
		if cur.keyHandlers == nil {
			continue
		}

		for _, handler := range cur.keyHandlers {
			handler(e)
			if e.stopped {
				return
			}
		}
	}
}
