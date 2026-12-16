package input

import (
	"slices"

	"github.com/mpgasior/tui-toolkit/draw"
	"github.com/mpgasior/tui-toolkit/hook"
)

type rect struct {
	X, Y, W, H int
}

func (r rect) Contains(x, y int) bool {
	return x >= r.X && x < r.X+r.W && y >= r.Y && y < r.Y+r.H
}

type hitMapEntry struct {
	scope  *hook.Scope
	bounds rect
}

type HitMap struct {
	entries []*hitMapEntry
}

func NewHitMap() *HitMap {
	return &HitMap{}
}

func (hm *HitMap) Clear() {
	hm.entries = hm.entries[:0]
}

func (hm *HitMap) Record(s *hook.Scope, r rect) {
	if s == nil || r.W <= 0 || r.H <= 0 {
		return
	}
	hm.entries = append(hm.entries, &hitMapEntry{
		scope:  s,
		bounds: r,
	})
}

func (hm *HitMap) HitTest(x, y int) (*hook.Scope, bool) {
	for _, e := range slices.Backward(hm.entries) {
		if e.bounds.Contains(x, y) {
			return e.scope, true
		}
	}

	return nil, false
}

func (hm *HitMap) OnDraw(s *hook.Scope) {
	s.OnDraw(func(s *hook.Scope, rf hook.RenderFunc) hook.RenderFunc {
		return func(sf *draw.Surface) {
			x, y := sf.Offset()
			r := rect{X: x + 1, Y: y + 1, W: sf.Width, H: sf.Height}
			hm.Record(s, r)

			rf(sf)
		}
	})
}

var hitMapCtx = hook.CreateContext(NewHitMap())

func ProvideHitMap(s *hook.Scope) *HitMap {
	hm := NewHitMap()
	s.OnBeforeRender(hm.Clear)

	hook.ProvideContext(s, hitMapCtx, hm)
	return hm
}

func UseHitMap(s *hook.Scope) *HitMap {
	hm := hook.UseContext(s, hitMapCtx)
	return hm
}
