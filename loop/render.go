package loop

import (
	"context"
	"time"

	"github.com/mpgasior/tui-toolkit/hook"
)

func ThrottleRender(fps time.Duration) (<-chan any, hook.NotifyFunc, func(ctx context.Context)) {
	ch := make(chan any, 1)

	notify := func() {
		select {
		case ch <- true:
		default:
		}
	}

	throttleCh := make(chan any, 1)
	throttle := func(ctx context.Context) {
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

	return throttleCh, notify, throttle
}
