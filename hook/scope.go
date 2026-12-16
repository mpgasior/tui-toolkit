package hook

import (
	"context"
	"iter"
	"maps"
	"slices"
	"sync"
)

type Scope struct {
	parent   *Scope
	children map[string]*Scope
	mounted  []string

	beforeRender []func()
	afterRender  []func()
	onDraw       []RenderMiddleware
	onUnmount    []func()

	refs        refs
	contextRefs contextRefs

	context context.Context
	cancel  context.CancelFunc
	wg      sync.WaitGroup

	notify func()
}

func NewScope(parent *Scope) *Scope {
	ctx, cancel := context.WithCancel(context.Background())
	s := &Scope{
		parent:   parent,
		children: make(map[string]*Scope),

		contextRefs: contextRefs{},
		refs:        refs{},

		context: ctx,
		cancel:  cancel,
	}

	if parent != nil {
		s.notify = parent.notify
	}

	return s
}

func (s *Scope) Parent() *Scope {
	return s.parent
}

func (s *Scope) Child(id string) (*Scope, bool) {
	cs, ok := s.children[id]
	return cs, ok
}

func (s *Scope) Children() iter.Seq2[string, *Scope] {
	return maps.All(s.children)
}

func (s *Scope) SetNotify(fn func()) {
	s.notify = fn

	for _, scope := range s.children {
		scope.SetNotify(fn)
	}
}

func (s *Scope) OnBeforeRender(fn func()) {
	s.beforeRender = append(s.beforeRender, fn)
}

func (s *Scope) OnAfterRender(fn func()) {
	s.afterRender = append(s.afterRender, fn)
}

func (s *Scope) OnDraw(mw RenderMiddleware) {
	s.onDraw = append(s.onDraw, mw)
}

func (s *Scope) OnUnmount(fn func()) {
	s.onUnmount = append(s.onUnmount, fn)
}

func (s *Scope) Render(comp Component) RenderFunc {
	s.refs.Reset()
	s.mounted = s.mounted[:0]

	for _, fn := range s.beforeRender {
		fn()
	}

	render := comp(s)

	for _, fn := range s.afterRender {
		fn()
	}

	for k, scope := range s.children {
		if !slices.Contains(s.mounted, k) {
			scope.Unmount()
			delete(s.children, k)
		}
	}

	for _, next := range slices.Backward(s.onDraw) {
		render = next(s, render)
	}

	return render
}

func (s *Scope) Mount(id string, comp Component) RenderFunc {
	target, ok := s.children[id]
	if !ok {
		target = NewScope(s)
		s.children[id] = target
	}

	s.mounted = append(s.mounted, id)

	render := target.Render(comp)
	return render
}

func (s *Scope) Unmount() {
	s.cancel()
	s.wg.Wait()

	for _, scope := range s.children {
		scope.Unmount()
	}
	s.children = nil

	for _, fn := range s.onUnmount {
		fn()
	}

	s.parent = nil
}
