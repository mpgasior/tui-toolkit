package layout

func Solve(total int, cs []Constraint) []int {
	n := len(cs)
	if n == 0 {
		return nil
	}
	sizes := make([]int, n)
	if total <= 0 {
		return sizes
	}

	used := 0
	flexCount := 0

	for i, c := range cs {
		avail := max(0, total-used)
		if avail == 0 {
			break
		}
		switch c.kind {
		case constraintFixed:
			w := min(c.val, avail)
			sizes[i] = w
			used += w
		case constraintPer:
			w := min((total*c.val)/100, avail)
			sizes[i] = w
			used += w
		case constraintFlex:
			flexCount++
		}
	}

	rem := max(0, total-used)
	if flexCount > 0 && rem > 0 {
		weights := make([]int, 0, flexCount)
		for _, c := range cs {
			if c.kind == constraintFlex {
				weights = append(weights, c.val)
			}
		}

		shares := Distribute(rem, weights...)
		j := 0
		for i, c := range cs {
			if c.kind == constraintFlex {
				sizes[i] = shares[j]
				j++
			}
		}
	}

	return sizes
}
