package loop

import (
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
	var buf []byte

	rerender := make(chan any, 1)
	schedule := func() {
		select {
		case rerender <- true:
		}
	}

	root := hook.Root(schedule)
	defer root.Unmount()

	w, h, err := term.GetSize()
	if err != nil {
		return err
	}

	front, back := gfx.NewBuffer(w, h), gfx.NewBuffer(w, h)

	hook.Go(root, ReadEvents(term.ReadContext, keys, mouse, paste))

	for {
		sf := draw.NewSurface(back)
		render := root.Render(comp)
		render(sf)

		if _, err := gfx.WriteBufferDiff(term, buf, front, back); err != nil {
			return err
		}

		back, front = front, back

		select {
		case <-rerender:
		case ke := <-keys:
			e := &hook.KeyEvent{Key: ke}
			hook.DispatchKey(root, e)
			if ke.Code == ansi.KeyCtrlC && !e.Stopped() {
				return nil
			}
		case me := <-mouse:
			hook.DispatchMouse(root, &hook.MouseEvent{Mouse: me})
		}
	}
}
