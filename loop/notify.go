package loop

import (
	"context"
	"time"

	"github.com/mpgasior/tui-toolkit/hook"
)

func Notify(s *hook.Scope, fps time.Duration) (chan any, func(ctx context.Context)) {
	ch := make(chan any, 1)
	throttleCh := make(chan any, 1)

	s.SetNotify(func() {
		select {
		case ch <- new(any):
		default:
		}
	})

	monitor := func(ctx context.Context) {
		ticker := time.NewTicker(fps)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				select {
				case <-ctx.Done():
					return
				case <-ch:
					select {
					case throttleCh <- new(any):
					default:
					}
				}
			}
		}
	}

	return throttleCh, monitor
}
