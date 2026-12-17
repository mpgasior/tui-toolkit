package loop

import (
	"bufio"
	"context"

	"github.com/mpgasior/tui-toolkit/event"
	"github.com/mpgasior/tui-toolkit/seq"
)

func Events() (<-chan any, func(fn seq.ReadContextFunc) func(ctx context.Context)) {
	ch := make(chan any)

	emit := func(ctx context.Context, e any) {
		select {
		case <-ctx.Done():
			return
		case ch <- e:
		}
	}

	reader := func(fn seq.ReadContextFunc) func(ctx context.Context) {
		return func(ctx context.Context) {
			escReader := seq.NewEscReader(ctx, fn)
			scanner := bufio.NewScanner(escReader)
			scanner.Split(seq.Scan)
			keyDecoder := event.NewKeyDecoder()
			mouseDecoder := event.NewMouseDecoder()
			pasteDecoder := event.NewPasteDecoder()

			for scanner.Scan() {
				token := scanner.Bytes()
				if p, ok := pasteDecoder.Decode(token); ok {
					emit(ctx, p)
					continue
				}
				if k, ok := keyDecoder.Decode(token); ok {
					emit(ctx, k)
					continue
				}
				if m, ok := mouseDecoder.Decode(token); ok {
					emit(ctx, m)
					continue
				}
			}

			if err := scanner.Err(); err != nil {
				emit(ctx, err)
			}
		}
	}

	return ch, reader
}
