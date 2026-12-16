package focus

import "github.com/mpgasior/tui-toolkit/hook"

func UseAuto(s *hook.Scope) Context {
	ctx := Use(s)

	hook.UseRef(s, func() any {
		ctx.Focus()
		return new(any)
	})

	return ctx
}
