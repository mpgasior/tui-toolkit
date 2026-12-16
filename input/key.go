package input

import (
	"github.com/mpgasior/tui-toolkit/event"
	"github.com/mpgasior/tui-toolkit/hook"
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

func OnKey(s *hook.Scope, fn KeyHandler) {
	if s == nil || fn == nil {
		return
	}
	kd := UseKeyDispatcher(s)
	if kd == nil {
		return
	}

	ref := hook.UseRef(s, func() *keyBucket {
		bucket := &keyBucket{}
		kd.buckets[s] = bucket

		s.OnBeforeRender(func() {
			bucket.handlers = bucket.handlers[:0]
		})

		s.OnUnmount(func() {
			delete(kd.buckets, s)
		})

		return bucket
	})

	ref.Current.handlers = append(ref.Current.handlers, fn)
}

type keyBucket struct {
	handlers []KeyHandler
}

type KeyDispatcher struct {
	buckets map[*hook.Scope]*keyBucket
}

func NewKeyDispatcher() *KeyDispatcher {
	return &KeyDispatcher{
		buckets: make(map[*hook.Scope]*keyBucket),
	}
}

func (kd *KeyDispatcher) Dispatch(target *hook.Scope, e *KeyEvent) {
	for cur := target; cur != nil; cur = cur.Parent() {
		bucket, ok := kd.buckets[cur]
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

var keyCtx = hook.CreateContext(NewKeyDispatcher())

func ProvideKeyDispatcher(s *hook.Scope) *KeyDispatcher {
	kd := NewKeyDispatcher()
	hook.ProvideContext(s, keyCtx, kd)
	return kd
}

func UseKeyDispatcher(s *hook.Scope) *KeyDispatcher {
	kd := hook.UseContext(s, keyCtx)
	return kd
}
