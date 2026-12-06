package layout

import "sort"

func Distribute(total int, weights ...int) []int {
	type allocation struct {
		index    int
		value    int
		fraction int
	}

	sumWeights := 0
	for _, w := range weights {
		sumWeights += w
	}

	if sumWeights == 0 {
		return make([]int, len(weights))
	}

	allocations := make([]allocation, len(weights))
	distributed := 0

	for i, w := range weights {
		value := (total * w) / sumWeights
		fraction := (total * w) % sumWeights

		allocations[i] = allocation{
			index:    i,
			value:    value,
			fraction: fraction,
		}

		distributed += value
	}

	leftover := total - distributed

	sort.Slice(allocations, func(i, j int) bool {
		return allocations[i].fraction > allocations[j].fraction
	})

	for i := range leftover {
		allocations[i].value += 1
	}

	result := make([]int, len(weights))
	for _, allocation := range allocations {
		result[allocation.index] = allocation.value
	}
	return result
}
