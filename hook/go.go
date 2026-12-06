package hook

import (
	"context"
	"sync"
)

func Go(s *Scope, fn func(ctx context.Context)) context.CancelFunc {
	ctx, cancel := context.WithCancel(s.context)
	s.wg.Go(func() {
		defer cancel()
		fn(ctx)
	})

	return cancel
}

type GoWaitFunc func()

func GoWait(s *Scope, fns ...func(ctx context.Context)) (context.CancelFunc, GoWaitFunc) {
	ctx, cancel := context.WithCancel(s.context)
	var wg sync.WaitGroup
	s.wg.Go(func() {
		for _, fn := range fns {
			wg.Go(func() {
				defer cancel()
				fn(ctx)
			})
		}
	})

	return cancel, wg.Wait
}
