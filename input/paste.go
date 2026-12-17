package input

import (
	"github.com/mpgasior/tui-toolkit/event"
	"github.com/mpgasior/tui-toolkit/hook"
)

type PasteEvent struct {
	event.Paste
	stopped bool
}

func (me *PasteEvent) StopPropagation() {
	me.stopped = true
}

func (me *PasteEvent) Stopped() bool {
	return me.stopped
}

type PasteHandler = func(e *PasteEvent)

func OnPaste(s *hook.Scope, fn PasteHandler) {
	if s == nil || fn == nil {
		return
	}

	pd := UsePasteDispatcher(s)
	if pd == nil {
		return
	}

	ref := hook.UseRef(s, func() *pasteBucket {
		bucket := &pasteBucket{}
		pd.buckets[s] = bucket

		s.OnBeforeRender(func() {
			bucket.handlers = bucket.handlers[:0]
		})

		s.OnUnmount(func() {
			delete(pd.buckets, s)
		})

		return bucket
	})

	ref.Current.handlers = append(ref.Current.handlers, fn)
}

type pasteBucket struct {
	handlers []PasteHandler
}

type PasteDispatcher struct {
	buckets map[*hook.Scope]*pasteBucket
}

func NewPasteDispatcher() *PasteDispatcher {
	return &PasteDispatcher{
		buckets: make(map[*hook.Scope]*pasteBucket),
	}
}

func (pd *PasteDispatcher) Dispatch(target *hook.Scope, e *PasteEvent) {
	for cur := target; cur != nil; cur = cur.Parent() {
		bucket, ok := pd.buckets[cur]
		if !ok {
			continue
		}
		for _, handler := range bucket.handlers {
			handler(e)
			if e.stopped {
				return
			}
		}
	}
}

var pasteCtx = hook.CreateContext(NewPasteDispatcher())

func ProvidePasteDispatcher(s *hook.Scope) *PasteDispatcher {
	pd := NewPasteDispatcher()
	hook.ProvideContext(s, pasteCtx, pd)
	return pd
}

func UsePasteDispatcher(s *hook.Scope) *PasteDispatcher {
	pd := hook.UseContext(s, pasteCtx)
	return pd
}
