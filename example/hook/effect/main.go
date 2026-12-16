package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/mpgasior/tui-toolkit/ansi"
	"github.com/mpgasior/tui-toolkit/draw"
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
	term, err := termio.OpenSession(os.Stdin, os.Stdout, termio.WithAltScreen)
	if err != nil {
		return err
	}
	defer term.Close()

	return loop.Run(term, app)
}

func app(s *hook.Scope) hook.RenderFunc {
	down := hook.UseState(s, false)

	counter := s.Mount("counter", counter(down.Get(), 100))
	clock := s.Mount("timer", clock)

	hook.OnKey(s, func(e *hook.KeyEvent) {
		switch e.Code {
		case ansi.KeyUp:
			down.Set(false)
		case ansi.KeyDown:
			down.Set(true)
		}
	})

	return func(sf *draw.Surface) {
		draw.Clear(sf)

		counter(sf)
		clockSlot := sf.Inset(1, 0, 0, 0)
		clock(clockSlot)
	}
}

func counter(down bool, init int) hook.Component {
	return func(s *hook.Scope) hook.RenderFunc {
		count := hook.UseState(s, init)

		hook.UseEffect(s, func() hook.EffectCleanup {
			return hook.Go(s, func(ctx context.Context) {
				timer := time.NewTicker(time.Second)
				defer timer.Stop()
				for {
					select {
					case <-ctx.Done():
						return
					case <-timer.C:
						count.Update(func(prev int) int {
							delta := 1
							if down {
								delta = -1
							}

							return prev + delta
						})
					}
				}
			})
		}, down)

		return func(sf *draw.Surface) {
			w := draw.NewTextWriter(sf)
			fmt.Fprintf(w, "%d", count.Get())
		}
	}
}

func clock(s *hook.Scope) hook.RenderFunc {
	now := hook.UseStateFn(s, time.Now)
	hook.UseEffect(s, func() hook.EffectCleanup {
		return hook.Go(s, func(ctx context.Context) {
			timer := time.NewTicker(time.Second)
			defer timer.Stop()
			for {
				select {
				case <-timer.C:
					now.Set(time.Now())
				case <-ctx.Done():
					return
				}
			}
		})
	})

	return func(sf *draw.Surface) {
		w := draw.NewTextWriter(sf)
		fmt.Fprintf(w, "%v", now.Get())
	}
}
