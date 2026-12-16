package main

import (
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
	term, err := termio.OpenSession(os.Stdin, os.Stdout, termio.WithAltScreen)
	if err != nil {
		return err
	}
	defer term.Close()

	return loop.Run(term, app())
}

type theme struct {
	Fg gfx.Color
	Bg gfx.Color
}

var themeKey = hook.CreateContext[theme](theme{})

func app() hook.Component {
	return func(s *hook.Scope) hook.RenderFunc {
		t := hook.UseState(s, theme{Fg: gfx.Red, Bg: gfx.Green})
		hook.ProvideContext(s, themeKey, t.Get())

		hook.OnKey(s, func(key *hook.KeyEvent) {
			switch key.Code {
			case ansi.KeyT:
				t.Update(func(prev theme) theme {
					return theme{
						Fg: prev.Bg,
						Bg: prev.Fg,
					}
				})
			}
		})

		tile := s.Mount("tile", tile())
		return func(sf *draw.Surface) {
			tile(sf)
		}
	}
}

func tile() hook.Component {
	return func(s *hook.Scope) hook.RenderFunc {
		theme := hook.UseContext(s, themeKey)

		return func(sf *draw.Surface) {
			style := gfx.StyleDefault.
				SetFgColor(theme.Fg).
				SetBgColor(theme.Bg)
			draw.Fill(sf, ' ', style)
		}
	}
}
