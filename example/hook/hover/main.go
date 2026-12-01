package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"

	"github.com/mpgasior/tui-toolkit/ansi"
	"github.com/mpgasior/tui-toolkit/draw"
	"github.com/mpgasior/tui-toolkit/event"
	"github.com/mpgasior/tui-toolkit/gfx"
	"github.com/mpgasior/tui-toolkit/hook"
	"github.com/mpgasior/tui-toolkit/seq"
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
		termio.WithMouseNormal,
		termio.WithMouseAny,
		termio.WithMouseSGR,
	)
	if err != nil {
		return err
	}
	defer term.Close()

	w, h, err := term.GetSize()
	if err != nil {
		return err
	}

	screen := gfx.NewScreen(w, h, nil)
	escReader := seq.NewEscReader(context.TODO(), term.ReadContext)
	scanner := bufio.NewScanner(escReader)
	scanner.Split(seq.Scan)
	keyDecoder := event.NewKeyDecoder()
	mouseDecoder := event.NewMouseDecoder()

	root := hook.Root(func() {})
	defer root.Unmount()

	for {
		sf := draw.NewSurface(screen.Back)
		render := root.Render(app())
		render(sf)

		screen.Swap()
		if _, err := screen.WriteTo(term); err != nil {
			return err
		}

		if scanner.Scan() {
			token := scanner.Bytes()
			if key, ok := keyDecoder.Decode(token); ok {
				if key.Code == ansi.KeyCtrlC {
					return nil
				}
				event := &hook.KeyEvent{
					Key: key,
				}
				hook.DispatchKey(root, event)
			}
			if mouse, ok := mouseDecoder.Decode(token); ok {
				event := &hook.MouseEvent{
					Mouse: mouse,
				}
				hook.DispatchMouse(root, event)
			}
		}

		if err := scanner.Err(); err != nil {
			return err
		}
	}
}

func app() hook.Component {
	return func(s *hook.Scope) hook.RenderFunc {
		xy, setXY := hook.State(s, &hook.MouseEvent{})
		hook.OnMouse(s, func(e *hook.MouseEvent) {
			hook.SetState(setXY, e)
		})
		hover := hook.HoverChain(s)

		link1 := s.Mount("link1", link("https://google.com"))
		link2 := s.Mount("link2", link("https://google.com"))
		link3 := s.Mount("link3", link("https://google.com"))

		return func(sf *draw.Surface) {
			draw.Clear(sf)

			if hover {
				draw.Fill(sf, ' ', gfx.StyleDefault.SetBgColor(gfx.Red))
			}
			writer := draw.NewTextWriter(sf)

			w, h := sf.Size()

			fmt.Fprintf(writer, "%v\r\n%d %d", xy, w, h)
			link1sf := sf.Inset(0, 0, h/2, w/2)
			link2sf := sf.Inset(h/2, 0, 0, w/2)
			link3sf := sf.Inset(h/2, w/2, 0, 0)

			draw.Clear(link1sf)
			draw.Clear(link2sf)
			draw.Clear(link3sf)
			link1(link1sf)
			link2(link2sf)
			link3(link3sf)
		}
	}
}

func link(text string) hook.Component {
	return func(s *hook.Scope) hook.RenderFunc {
		hover := hook.Hover(s)

		return func(sf *draw.Surface) {
			style := gfx.StyleDefault
			if hover {
				style = style.
					SetAttr(gfx.AttrUnderline).
					SetBgColor(gfx.Red).
					SetFgColor(gfx.Green)
			}

			draw.Box(sf, draw.BoxOptions{})
			draw.String(sf.Inset(1, 1, 1, 1), text, draw.WithTextWriterStyle(style))
			w, h := sf.Size()
			x, y := sf.Offset()
			draw.String(sf.Inset(h-2, 1, 1, 1), fmt.Sprintf("%d %d %d %d", x, y, w, h), draw.WithTextWriterStyle(style))
		}
	}
}
