package hook

import (
	"github.com/mpgasior/tui-toolkit/event"
	"github.com/mpgasior/tui-toolkit/geom"
)

type MouseHandler = func(e *MouseEvent)

type MouseEvent struct {
	event.Mouse
	stopped bool
}

func (me *MouseEvent) StopPropagation() {
	me.stopped = true
}

func (me *MouseEvent) Stopped() bool {
	return me.stopped
}

func OnMouse(s *Scope, fn MouseHandler) {
	s.mouseHandlers = append(s.mouseHandlers, fn)
}

func DispatchMouse(s *Scope, e *MouseEvent) {
	hitTest := func(r geom.Rect) bool {
		return r.W > 0 && r.H > 0 && r.Contains(e.X-1, e.Y-1)
	}

	cur := s
	for hitTest(cur.bounds) {
		prev := cur
		for _, child := range cur.children {
			if hitTest(child.bounds) {
				cur = child
				break
			}
		}

		if prev == cur {
			break
		}
	}

	state := useHover(s)
	state.SetHover(cur)

	for ; cur != nil; cur = cur.parent {
		if cur.mouseHandlers == nil {
			continue
		}

		for _, handler := range cur.mouseHandlers {
			handler(e)
			if e.stopped {
				return
			}
		}
	}
}
