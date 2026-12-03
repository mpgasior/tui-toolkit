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

func (ke *MouseEvent) StopPropagation() {
	ke.stopped = true
}

func OnMouse(s *Scope, fn MouseHandler) {
	s.mouseHandlers = append(s.mouseHandlers, fn)
}

func DispatchMouse(s *Scope, e *MouseEvent) {
	hitTest := func(r geom.Rect) bool {
		return r.W > 0 && r.H > 0 && r.Contains(e.X-1, e.Y-1)
	}

	cursor := s
	for hitTest(cursor.bounds) {
		prev := cursor
		for _, child := range cursor.children {
			if hitTest(child.bounds) {
				cursor = child
				break
			}
		}

		if prev == cursor {
			break
		}
	}

	state := useHover(s)
	state.SetHover(cursor)

	for ; cursor != nil; cursor = cursor.parent {
		if cursor.mouseHandlers == nil {
			continue
		}

		for _, handler := range cursor.mouseHandlers {
			handler(e)
			if e.stopped {
				return
			}
		}
	}
}
