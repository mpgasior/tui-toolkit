package main

import (
	"fmt"
	"log"
	"os"

	"github.com/mpgasior/tui-toolkit/ansi"
	"github.com/mpgasior/tui-toolkit/draw"
	"github.com/mpgasior/tui-toolkit/gfx"
	"github.com/mpgasior/tui-toolkit/hook"
	"github.com/mpgasior/tui-toolkit/loop"
	"github.com/mpgasior/tui-toolkit/termio"
)

func main() {
	if err := run(); err != nil {
		log.Fatalln(err)
	}
}

func run() (err error) {
	counter := func(title string) hook.Component {
		return func(s *hook.Scope) hook.RenderFunc {
			state := hook.UseState(s, 42)

			incr := func(delta int) {
				state.Update(func(prev int) int { return prev + delta })
			}

			hook.OnKey(s, func(e *hook.KeyEvent) {
				switch e.Code {
				case ansi.KeyUp:
					e.StopPropagation()
					incr(1)
				case ansi.KeyDown:
					e.StopPropagation()
					incr(-1)
				}
			})

			focus, _ := hook.Focus(s)

			return func(sf *draw.Surface) {
				boxOptions := draw.BoxOptions{
					Border: draw.BoxBorderThin,
					Style:  gfx.StyleDefault,
				}
				if focus {
					boxOptions.Style = gfx.StyleDefault.SetFgColor(gfx.Green)
				}
				draw.Box(sf, boxOptions)
				draw.String(sf.Inset(0, 0, 0, 2), title, draw.WithTextWriterStyle(boxOptions.Style))

				w := draw.NewTextWriter(sf.Inset(1, 1, 1, 1))
				fmt.Fprintf(w, "counter = %d", state.Get())
			}
		}
	}

	grid := func(s *hook.Scope) hook.RenderFunc {
		counter1 := s.Mount("top-left", counter("[1]"))
		counter2 := s.Mount("top-right", counter("[2]"))
		counter3 := s.Mount("bottom-left", counter("[3]"))
		counter4 := s.Mount("bottom-right", counter("[4]"))

		setFocus := hook.FocusChild(s)

		hook.OnKey(s, func(e *hook.KeyEvent) {
			switch e.R {
			case '1':
				setFocus("top-left")
			case '2':
				setFocus("top-right")
			case '3':
				setFocus("bottom-left")
			case '4':
				setFocus("bottom-right")
			}
		})

		return func(sf *draw.Surface) {
			w, h := sf.Size()
			lw, rw := w/2, w-w/2
			th, bh := h/2, h-h/2

			topLeft := sf.Sub(0, 0, lw, th)
			topRight := sf.Sub(lw, 0, rw, th)
			bottomLeft := sf.Sub(0, th, lw, bh)
			bottomRight := sf.Sub(lw, th, rw, bh)

			counter1(topLeft)
			counter2(topRight)
			counter3(bottomLeft)
			counter4(bottomRight)
		}
	}

	term, err := termio.OpenSession(os.Stdin, os.Stdout, termio.WithAltScreen)
	if err != nil {
		return err
	}
	defer term.Close()

	return loop.Run(term, grid)
}
