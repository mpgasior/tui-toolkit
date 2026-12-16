package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/mpgasior/tui-toolkit/draw"
	"github.com/mpgasior/tui-toolkit/hook"
	"github.com/mpgasior/tui-toolkit/layout"
	"github.com/mpgasior/tui-toolkit/loop"
	"github.com/mpgasior/tui-toolkit/termio"
)

func main() {
	if err := run(); err != nil {
		log.Fatalln(err)
	}
}

func run() (err error) {
	term, err := termio.OpenSession(os.Stdin, os.Stdout,
		termio.WithAltScreen,
	)
	if err != nil {
		return err
	}
	defer term.Close()

	if err := loop.Run(term, app); err != nil {
		return err
	}

	return nil
}

func app(s *hook.Scope) hook.RenderFunc {
	footer := s.Mount("footer", clock)

	return func(sf *draw.Surface) {
		top, content := layout.CutH(sf, 1)
		content, bottom := layout.CutH(content, -1)
		left, center, right := layout.SplitV3(content, layout.Flex(1), layout.Flex(2), layout.Flex(1))

		draw.String(top, "header")
		draw.String(left, "left")
		draw.String(center, "center")
		draw.String(right, "right")
		footer(bottom)
	}
}

func clock(s *hook.Scope) hook.RenderFunc {
	now := hook.UseStateFn(s, time.Now)

	hook.UseEffect(s, func() hook.EffectCleanup {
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
