package layout

import "cmp"

type Constraint struct {
	val  int
	kind constraintKind
}

type constraintKind uint8

const (
	constraintFixed constraintKind = iota
	constraintPer
	constraintFlex
)

func Fixed(cells int) Constraint { return Constraint{val: max(0, cells), kind: constraintFixed} }
func Per(pct int) Constraint     { return Constraint{val: clamp(pct, 0, 100), kind: constraintPer} }
func Flex(weight int) Constraint { return Constraint{val: max(1, weight), kind: constraintFlex} }

func clamp[T cmp.Ordered](v, lo, hi T) T {
	return min(max(v, lo), hi)
}
