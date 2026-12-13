package loop

import (
	"bufio"
	"context"

	"github.com/mpgasior/tui-toolkit/event"
	"github.com/mpgasior/tui-toolkit/seq"
)

func ReadEvents(
	fn seq.ReadContextFunc,
	keys chan<- event.Key,
	mouse chan<- event.Mouse,
	paste chan<- event.Paste,
) func(ctx context.Context) {
	return func(ctx context.Context) {
		escReader := seq.NewEscReader(ctx, fn)
		scanner := bufio.NewScanner(escReader)
		scanner.Split(seq.Scan)
		keyDecoder := event.NewKeyDecoder()
		mouseDecoder := event.NewMouseDecoder()
		pasteDecoder := event.NewPasteDecoder()

		for scanner.Scan() {
			token := scanner.Bytes()
			if k, ok := keyDecoder.Decode(token); ok {
				select {
				case <-ctx.Done():
					return
				case keys <- k:
					continue
				}
			}
			if m, ok := mouseDecoder.Decode(token); ok {
				select {
				case <-ctx.Done():
					return
				case mouse <- m:
					continue
				}
			}
			if p, ok := pasteDecoder.Decode(token); ok {
				select {
				case <-ctx.Done():
					return
				case paste <- p:
					continue
				}
			}
		}

		if err := scanner.Err(); err != nil {
			//TODO
		}
	}
}
