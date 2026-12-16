package input

import (
	"github.com/mpgasior/tui-toolkit/hook"
)

type HoverState struct {
	target *hook.Scope
}

func (hs *HoverState) Update(target *hook.Scope) {
	hs.target = target
}

var hoverCtx = hook.CreateContext(&HoverState{})

func ProvideHoverState(s *hook.Scope) *HoverState {
	hs := &HoverState{}
	hook.ProvideContext(s, hoverCtx, hs)
	return hs
}

func UseHoverState(s *hook.Scope) *HoverState {
	hs := hook.UseContext(s, hoverCtx)
	return hs
}

func Hover(s *hook.Scope) bool {
	hs := UseHoverState(s)
	if hs == nil {
		return false
	}

	hook.UseRef(s, func() any {
		if hm := UseHitMap(s); hm != nil {
			hm.OnDraw(s)
		}
		return nil
	})

	for cur := hs.target; cur != nil; cur = cur.Parent() {
		if cur == s {
			return true
		}
	}

	return false
}
