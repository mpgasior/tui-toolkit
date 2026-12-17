package loop

import (
	"context"
	"time"

	"github.com/mpgasior/tui-toolkit/ansi"
	"github.com/mpgasior/tui-toolkit/draw"
	"github.com/mpgasior/tui-toolkit/emitter"
	"github.com/mpgasior/tui-toolkit/event"
	"github.com/mpgasior/tui-toolkit/focus"
	"github.com/mpgasior/tui-toolkit/gfx"
	"github.com/mpgasior/tui-toolkit/hook"
	"github.com/mpgasior/tui-toolkit/input"
	"github.com/mpgasior/tui-toolkit/quit"
	"github.com/mpgasior/tui-toolkit/seq"
	"github.com/mpgasior/tui-toolkit/suspend"
	"github.com/mpgasior/tui-toolkit/termio"
)

type EventHandler func(e any) bool

type Runner struct {
	root *hook.Scope

	onEvent []EventHandler

	notify  <-chan any
	monitor func(context.Context)

	event  <-chan any
	reader func(seq.ReadContextFunc) func(context.Context)

	emitter *emitter.Emitter

	buf []byte
}

func New(s *hook.Scope) *Runner {
	r := &Runner{
		root: s,
	}

	r.emitter = emitter.Provide(s)
	focus.Provide(s)
	input.ProvideHitMap(s)

	r.event, r.reader = Events()
	r.notify, r.monitor = Notify(r.root, time.Second/60)

	return r
}

func (r *Runner) OnEvent(fn EventHandler) {
	r.onEvent = append(r.onEvent, fn)
}

func (r *Runner) Run(term termio.Session, comp hook.Component) error {
	w, h, err := term.GetSize()
	if err != nil {
		return err
	}

	front, back := gfx.NewBuffer(w, h), gfx.NewBuffer(w, h)

	cancel, wait := hook.GoWait(r.root, r.monitor, r.reader(term.ReadContext))

	for {
		sf := draw.NewSurface(back)
		render := r.root.Render(comp)
		render(sf)

		if _, err := gfx.WriteBufferDiff(term, r.buf, front, back); err != nil {
			return err
		}

		back, front = front, back

		select {
		case <-r.notify:
		case <-term.OnResize():
			w, h, err = term.GetSize()
			if err != nil {
				return err
			}
			front, back = gfx.NewBuffer(w, h), gfx.NewBuffer(w, h)
			if _, err := gfx.WriteBufferDiff(term, r.buf, nil, back); err != nil {
				return err
			}
		case e := <-r.emitter.C():
			switch e := e.(type) {
			case quit.Action:
				return nil
			case suspend.Func:
				cancel()
				wait()

				fn := e(term.In(), term.Out())
				if err := term.Suspend(fn); err != nil {
					return err
				}

				cancel, wait = hook.GoWait(r.root, r.monitor, r.reader(term.ReadContext))
				if _, err := gfx.WriteBufferDiff(term, r.buf, nil, back); err != nil {
					return err
				}
			default:
				for _, h := range r.onEvent {
					if h(e) {
						break
					}
				}
			}
		case e := <-r.event:
			switch e := e.(type) {
			case event.Key:
				if exit := r.handleKey(e); exit {
					return nil
				}
			case event.Mouse:
				r.handleMouse(e)
			case event.Paste:
				r.handlePaste(e)
			case error:
				return e
			}
		}
	}
}

func (r *Runner) handleKey(e event.Key) (exit bool) {
	if kd := input.UseKeyDispatcher(r.root); kd != nil {
		ke := &input.KeyEvent{Key: e}
		target := r.root
		if st := focus.UseContext(r.root); st != nil {
			target = st.Target()
		}
		kd.Dispatch(target, ke)
		if ke.Code == ansi.KeyCtrlC && !ke.Stopped() {
			return true
		}
	}
	return false
}

func (r *Runner) handleMouse(e event.Mouse) {
	if md := input.UseMouseDispatcher(r.root); md != nil {
		me := &input.MouseEvent{Mouse: e}
		md.Dispatch(r.root, me)

		if hm := input.UseHitMap(r.root); hm != nil {
			if hs := input.UseHoverState(r.root); hs != nil {
				target, _ := hm.HitTest(e.X, e.Y)
				hs.Update(target)
			}
		}
	}
}

func (r *Runner) handlePaste(e event.Paste) {
	if pd := input.UsePasteDispatcher(r.root); pd != nil {
		pe := &input.PasteEvent{Paste: e}
		target := r.root
		if st := focus.UseContext(r.root); st != nil {
			target = st.Target()
		}
		pd.Dispatch(target, pe)
	}
}
