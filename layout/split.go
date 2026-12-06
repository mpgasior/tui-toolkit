package layout

import "github.com/mpgasior/tui-toolkit/draw"

func SplitV(sf *draw.Surface, cs ...Constraint) []*draw.Surface {
	widths := Solve(sf.Width, cs)
	out := make([]*draw.Surface, len(widths))
	x := 0
	for i, w := range widths {
		out[i] = sf.Sub(x, 0, w, sf.Height)
		x += w
	}
	return out
}

func SplitH(sf *draw.Surface, cs ...Constraint) []*draw.Surface {
	heights := Solve(sf.Height, cs)
	out := make([]*draw.Surface, len(heights))
	y := 0
	for i, h := range heights {
		out[i] = sf.Sub(0, y, sf.Width, h)
		y += h
	}
	return out
}

func SplitV2(sf *draw.Surface, cs ...Constraint) (s0, s1 *draw.Surface) {
	split := SplitV(sf, cs[0], cs[1])
	return split[0], split[1]
}

func SplitV3(sf *draw.Surface, cs ...Constraint) (s0, s1, s2 *draw.Surface) {
	split := SplitV(sf, cs[0], cs[1], cs[2])
	return split[0], split[1], split[2]
}

func SplitH2(sf *draw.Surface, cs ...Constraint) (s0, s1 *draw.Surface) {
	split := SplitH(sf, cs[0], cs[1])
	return split[0], split[1]
}

func SplitH3(sf *draw.Surface, cs ...Constraint) (s0, s1, s2 *draw.Surface) {
	split := SplitH(sf, cs[0], cs[1], cs[2])
	return split[0], split[1], split[2]
}
