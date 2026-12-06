package layout

import "github.com/mpgasior/tui-toolkit/draw"

func CutV(sf *draw.Surface, pos int) (left, right *draw.Surface) {
	cut := resolveCut(sf.Width, pos)
	left = sf.Sub(0, 0, cut, sf.Height)
	right = sf.Sub(cut, 0, sf.Width-cut, sf.Height)
	return left, right
}

func CutH(sf *draw.Surface, pos int) (top, bottom *draw.Surface) {
	cut := resolveCut(sf.Height, pos)
	top = sf.Sub(0, 0, sf.Width, cut)
	bottom = sf.Sub(0, cut, sf.Width, sf.Height-cut)
	return top, bottom
}

func CutVPer(sf *draw.Surface, pct int) (left, right *draw.Surface) {
	pct = clamp(pct, 0, 100)
	weights := Distribute(sf.Width, pct, 100-pct)
	return CutV(sf, weights[0])
}

func CutHPer(sf *draw.Surface, pct int) (top, bottom *draw.Surface) {
	pct = clamp(pct, 0, 100)
	heights := Distribute(sf.Height, pct, 100-pct)
	return CutH(sf, heights[0])
}

func resolveCut(span, pos int) int {
	if span <= 0 {
		return 0
	}
	if pos > span {
		return span
	}
	if pos < 0 {
		pos += span
	}
	if pos < 0 {
		return 0
	}
	return pos
}
