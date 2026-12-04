package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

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

	if err := loop.Run(term, clock); err != nil {
		return err
	}

	return nil
}

func clock(s *hook.Scope) hook.RenderFunc {
	now := hook.StateFn(s, time.Now)

	hook.Effect(s, func() hook.EffectCleanup {
		cancel := hook.Go(s, func(ctx context.Context) {
			for {
				select {
				case <-ctx.Done():
					return
				case <-time.After(time.Millisecond * 100):
					now.Set(time.Now())
				}
			}
		})

		return cancel
	})

	return func(sf *draw.Surface) {
		w := draw.NewTextWriter(sf)
		fmt.Fprintf(w, "%v", now.Get())
	}
}
