package hook

import (
	"context"
	"slices"
	"sync"

	"github.com/mpgasior/tui-toolkit/draw"
	"github.com/mpgasior/tui-toolkit/geom"
)

type Scope struct {
	parent   *Scope
	children map[string]*Scope
	mounted  []string

	bounds geom.Rect

	focusMgr *focusManager
	hoverMgr *hoverManager

	keyHandlers   []KeyHandler
	mouseHandlers []MouseHandler

	providerRefs ProviderRefs
	stateRefs    *stateRefs
	effectRefs   *effectRefs

	context context.Context
	cancel  context.CancelFunc
	wg      sync.WaitGroup

	schedule func()
}

func NewScope(parent *Scope) *Scope {
	ctx, cancel := context.WithCancel(context.Background())
	s := &Scope{
		parent:   parent,
		children: make(map[string]*Scope),

		providerRefs: ProviderRefs{},
		stateRefs:    &stateRefs{},
		effectRefs:   &effectRefs{},

		context: ctx,
		cancel:  cancel,
	}

	if parent != nil {
		s.focusMgr = parent.focusMgr
		s.hoverMgr = parent.hoverMgr
		s.schedule = parent.schedule
	}

	return s
}

func (s *Scope) Render(comp Component) RenderFunc {
	s.renderBegin()
	render := comp(s)
	s.renderEnd()

	return func(sf *draw.Surface) {
		x, y := sf.Offset()
		s.bounds = geom.Rect{
			X: x, Y: y,
			W: sf.Width, H: sf.Height,
		}

		render(sf)
	}
}

func (s *Scope) renderBegin() {
	s.stateRefs.Reset()
	s.effectRefs.Reset()
	s.mounted = s.mounted[:0]
	s.keyHandlers = s.keyHandlers[:0]
	s.mouseHandlers = s.mouseHandlers[:0]
}

func (s *Scope) renderEnd() {
	for k, v := range s.children {
		if !slices.Contains(s.mounted, k) {
			v.Unmount()
			delete(s.children, k)
		}
	}
}

func (s *Scope) Mount(id string, comp Component) RenderFunc {
	target, ok := s.children[id]
	if !ok {
		target = NewScope(s)
		s.children[id] = target
	}

	s.mounted = append(s.mounted, id)

	render := target.Render(comp)

	return func(sf *draw.Surface) {
		x, y := sf.Offset()
		target.bounds = geom.Rect{
			X: x, Y: y,
			W: sf.Width, H: sf.Height,
		}

		render(sf)
	}
}

func (s *Scope) Unmount() {
	s.cancel()
	s.wg.Wait()

	s.keyHandlers = nil
	s.stateRefs = nil
	s.effectRefs = nil

	for _, scope := range s.children {
		scope.Unmount()
	}
	s.children = nil

	if s.focusMgr.IsFocused(s) {
		s.focusMgr.SetFocus(s.parent)
	}

	if s.hoverMgr.IsHovered(s) {
		s.hoverMgr.SetHover(s.parent)
	}

	s.parent = nil
}
