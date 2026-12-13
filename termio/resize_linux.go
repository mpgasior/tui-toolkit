package termio

import (
	"context"
	"os"
	"os/signal"
	"sync"

	"github.com/mpgasior/tui-toolkit/scope"
	"golang.org/x/sys/unix"
)

func newResizeStep() scope.Step[*session] {
	ch := make(chan os.Signal, 1)

	var wg sync.WaitGroup
	ctx, cancel := context.WithCancel(context.TODO())
	return scope.Step[*session]{
		Apply: func(s *session) error {
			signal.Notify(ch, unix.SIGWINCH)

			wg.Go(func() {
				for {
					select {
					case <-ctx.Done():
						return
					case <-ch:
						select {
						case s.resize <- true:
						default:
						}
					}
				}
			})

			return nil
		},
		Restore: func(s *session) error {
			signal.Stop(ch)
			cancel()
			wg.Wait()
			return nil
		},
	}
}
