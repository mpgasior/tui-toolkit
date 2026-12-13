package loop

import (
	"time"

	"github.com/mpgasior/tui-toolkit/ansi"
	"github.com/mpgasior/tui-toolkit/draw"
	"github.com/mpgasior/tui-toolkit/event"
	"github.com/mpgasior/tui-toolkit/gfx"
	"github.com/mpgasior/tui-toolkit/hook"
	"github.com/mpgasior/tui-toolkit/termio"
)

func Run(term termio.Session, comp hook.Component) error {
	keys := make(chan event.Key)
	mouse := make(chan event.Mouse)
	paste := make(chan event.Paste)

	reader := ReadEvents(term.ReadContext, keys, mouse, paste)
	notifyCh, notify, throttle := ThrottleRender(time.Second / 60)

	root := hook.Root(notify)
	defer root.Unmount()

	cancel, wait := hook.GoWait(root, throttle, reader)
	defer func() { cancel(); wait() }()

	suspend := ProvideSuspend(root, term)

	w, h, err := term.GetSize()
	if err != nil {
		return err
	}

	var buf []byte
	front, back := gfx.NewBuffer(w, h), gfx.NewBuffer(w, h)

	for {
		sf := draw.NewSurface(back)
		render := root.Render(comp)
		render(sf)

		if _, err := gfx.WriteBufferDiff(term, buf, front, back); err != nil {
			return err
		}

		back, front = front, back

		select {
		case fn := <-suspend:
			cancel()
			wait()

			if err := term.Suspend(fn); err != nil {
				return err
			}

			cancel, wait = hook.GoWait(root, throttle, reader)
			if _, err := gfx.WriteBufferDiff(term, buf, nil, back); err != nil {
				return err
			}
		case <-notifyCh:
		case k := <-keys:
			e := &hook.KeyEvent{Key: k}
			hook.DispatchKey(root, e)
			if k.Code == ansi.KeyCtrlC && !e.Stopped() {
				return nil
			}
		case m := <-mouse:
			hook.DispatchMouse(root, &hook.MouseEvent{Mouse: m})
		case <-paste:
		case <-term.OnResize():
			w, h, err = term.GetSize()
			if err != nil {
				return err
			}
			front, back = gfx.NewBuffer(w, h), gfx.NewBuffer(w, h)
			if _, err := gfx.WriteBufferDiff(term, buf, nil, back); err != nil {
				return err
			}
		}
	}
}
