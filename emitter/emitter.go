package emitter

import "github.com/mpgasior/tui-toolkit/hook"

type Action any

type Emitter struct {
	ch chan Action
}

func New(bufSize int) *Emitter {
	return &Emitter{
		ch: make(chan Action, bufSize),
	}
}

func (e *Emitter) Emit(a Action) {
	select {
	case e.ch <- a:
	default:
	}
}

func (e *Emitter) C() <-chan Action {
	return e.ch
}

var emitterCtx = hook.CreateContext[*Emitter](nil)

func Provide(s *hook.Scope) *Emitter {
	em := New(16)
	hook.ProvideContext(s, emitterCtx, em)
	return em
}

func Use(s *hook.Scope) *Emitter {
	return hook.UseContext(s, emitterCtx)
}

func Emit(s *hook.Scope, act Action) {
	if em := Use(s); em != nil {
		em.Emit(act)
	}
}
