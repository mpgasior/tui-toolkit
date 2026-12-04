package loop

import (
	"context"
	"time"

	"github.com/mpgasior/tui-toolkit/hook"
)

func ThrottleRender() (<-chan any, hook.NotifyFunc, func(ctx context.Context)) {
	ch := make(chan any, 1)

	notify := func() {
		select {
		case ch <- true:
		default:
		}
	}

	throttleCh := make(chan any, 1)
	throttle := func(ctx context.Context) {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()

		for {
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

	return throttleCh, notify, throttle
}
