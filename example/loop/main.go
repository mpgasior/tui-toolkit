package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/exec"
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

	if err := loop.Run(term, app); err != nil {
		return err
	}

	return nil
}

func app(s *hook.Scope) hook.RenderFunc {
	editor := s.Mount("editor", editor)
	clock := s.Mount("clock", clock)

	focus := hook.FocusChild(s)
	focus("editor")

	return func(sf *draw.Surface) {
		editor(sf)
		clock(sf.Inset(sf.Height-1, 0, 0, 0))
	}
}

func editor(s *hook.Scope) hook.RenderFunc {
	exitCode := hook.UseState[error](s, nil)

	hook.OnKey(s, func(e *hook.KeyEvent) {
		if e.Code != ansi.KeyE {
			return
		}

		in, out, suspend := hook.Suspend(s)
		suspend(func() {
			editor := os.Getenv("EDITOR")
			cmd := exec.Command(editor)
			cmd.Env = os.Environ()
			cmd.Stdin = in
			cmd.Stdout = out
			cmd.Stderr = out

			err := cmd.Run()
			exitCode.Set(err)
		})
	})

	return func(sf *draw.Surface) {
		w := draw.NewTextWriter(sf)
		fmt.Fprintf(w, "Editor exit code: %v", exitCode.Get())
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
