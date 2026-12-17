package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/mpgasior/tui-toolkit/ansi"
	"github.com/mpgasior/tui-toolkit/draw"
	"github.com/mpgasior/tui-toolkit/event"
	"github.com/mpgasior/tui-toolkit/focus"
	"github.com/mpgasior/tui-toolkit/gfx"
	"github.com/mpgasior/tui-toolkit/hook"
	"github.com/mpgasior/tui-toolkit/input"
	"github.com/mpgasior/tui-toolkit/layout"
	"github.com/mpgasior/tui-toolkit/loop"
	"github.com/mpgasior/tui-toolkit/quit"
	"github.com/mpgasior/tui-toolkit/termio"
)

func main() {
	if err := run(); err != nil {
		log.Fatalln(err)
	}
}

func run() error {
	term, err := termio.OpenSession(os.Stdin, os.Stdout,
		termio.WithAltScreen,
		termio.WithMouseNormal,
		termio.WithMouseAny,
		termio.WithMouseSGR,
		termio.WithBracketedPaste,
	)
	if err != nil {
		return err
	}
	defer term.Close()

	root := hook.NewScope(nil)
	defer root.Unmount()

	runner := loop.New(root)
	return runner.Run(term, app())
}

func app() hook.Component {
	return func(s *hook.Scope) hook.RenderFunc {
		input.OnKey(s, func(ev *input.KeyEvent) {
			switch ev.R {
			case '1':
				ev.StopPropagation()
				focus.Child(s, "counter1")
			case '2':
				ev.StopPropagation()
				focus.Child(s, "counter2")
			}
		})

		pasted := hook.UseState(s, "")
		input.OnPaste(s, func(e *input.PasteEvent) {
			e.StopPropagation()
			pasted.Set(string(e.Paste))
		})

		counter1 := s.Mount("counter1", counter("1"))
		counter2 := s.Mount("counter2", counter("2"))
		shutdown := s.Mount("shutdown", shutdown(30*time.Second))

		return func(sf *draw.Surface) {
			draw.Clear(sf)

			top, middle, bottom := layout.SplitH3(sf, layout.Flex(1), layout.Flex(1), layout.Fixed(1))
			left, right := layout.SplitV2(top, layout.Per(50), layout.Per(50))

			counter1(left)
			counter2(right)

			draw.Box(middle, draw.DefaultBoxOptions)
			draw.String(middle.Inset(0, 0, 0, 2), "Pasted")
			draw.String(middle.Inset(1, 1, 1, 1), pasted.Get())

			shutdown(bottom)
		}
	}
}

func shutdown(t time.Duration) hook.Component {
	return func(s *hook.Scope) hook.RenderFunc {
		left := hook.UseState(s, t)
		quit := quit.Use(s)

		hook.UseEffect(s, func() hook.EffectCleanup {
			cancel := hook.Go(s, func(ctx context.Context) {
				timer := time.NewTimer(t)
				defer timer.Stop()

				delta := 100 * time.Millisecond

				for {
					select {
					case <-timer.C:
						quit()
						return
					case <-time.After(delta):
						left.Update(func(prev time.Duration) time.Duration { return prev - delta })
					case <-ctx.Done():
						return
					}
				}
			})
			return cancel
		})

		return func(sf *draw.Surface) {
			draw.String(sf, fmt.Sprintf("Time left: %v", left.Get()))
		}
	}
}

func counter(title string) hook.Component {
	return func(s *hook.Scope) hook.RenderFunc {
		counter := hook.UseState(s, 100)

		incr := func(delta int) func(int) int {
			return func(prev int) int { return prev + delta }
		}

		input.OnKey(s, func(ev *input.KeyEvent) {
			switch ev.Code {
			case ansi.KeyUp:
				ev.StopPropagation()
				counter.Update(incr(1))
			case ansi.KeyDown:
				ev.StopPropagation()
				counter.Update(incr(-1))
			}
		})

		input.OnMouse(s, func(ev *input.MouseEvent) {
			if ev.Action == event.MouseActionPress {
				ev.StopPropagation()
				counter.Update(incr(100))
			}
		})

		hover := input.Hover(s)
		st := focus.Use(s)

		return func(sf *draw.Surface) {
			style := gfx.StyleDefault
			if hover {
				style = style.SetBgColor(gfx.White)
			}

			opts := draw.DefaultBoxOptions
			opts.Style = style
			if st.Focused {
				opts.Style = style.SetFgColor(gfx.Green)
			}

			opt := draw.WithTextWriterStyle(style)

			draw.Fill(sf, ' ', style)
			draw.Box(sf, opts)
			draw.String(sf.Inset(0, 0, 0, 2), title, opt)
			draw.String(sf.Inset(1, 1, 1, 1), fmt.Sprintf("%d", counter.Get()), opt)
		}
	}
}
