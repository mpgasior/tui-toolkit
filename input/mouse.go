package input

import (
	"github.com/mpgasior/tui-toolkit/event"
	"github.com/mpgasior/tui-toolkit/hook"
)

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

type MouseHandler = func(e *MouseEvent)

func OnMouse(s *hook.Scope, fn MouseHandler) {
	if s == nil || fn == nil {
		return
	}

	md := UseMouseDispatcher(s)
	if md == nil {
		return
	}

	ref := hook.UseRef(s, func() *mouseBucket {
		bucket := &mouseBucket{}
		md.buckets[s] = bucket

		s.OnBeforeRender(func() {
			bucket.handlers = bucket.handlers[:0]
		})

		if hm := UseHitMap(s); hm != nil {
			hm.OnDraw(s)
		}

		s.OnUnmount(func() {
			delete(md.buckets, s)
		})

		return bucket
	})

	ref.Current.handlers = append(ref.Current.handlers, fn)
}

type mouseBucket struct {
	handlers []MouseHandler
}

type MouseDispatcher struct {
	x, y    int
	buckets map[*hook.Scope]*mouseBucket
}

func NewMouseDispatcher() *MouseDispatcher {
	return &MouseDispatcher{
		buckets: make(map[*hook.Scope]*mouseBucket),
	}
}

func (md *MouseDispatcher) Dispatch(s *hook.Scope, e *MouseEvent) {
	hm := UseHitMap(s)
	if hm == nil {
		return
	}

	scope, ok := hm.HitTest(e.X, e.Y)
	if !ok {
		return
	}

	for cur := scope; cur != nil; cur = cur.Parent() {
		bucket, ok := md.buckets[cur]
		if !ok {
			continue
		}
		for _, fn := range bucket.handlers {
			fn(e)
			if e.Stopped() {
				return
			}
		}
	}
}

var mouseCtx = hook.CreateContext(NewMouseDispatcher())

func ProvideMouseDispatcher(s *hook.Scope) *MouseDispatcher {
	md := NewMouseDispatcher()
	hook.ProvideContext(s, mouseCtx, md)
	return md
}

func UseMouseDispatcher(s *hook.Scope) *MouseDispatcher {
	md := hook.UseContext(s, mouseCtx)
	return md
}
