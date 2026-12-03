package hook

type hoverState struct {
	target *Scope
}

func (hs *hoverState) SetHover(s *Scope) {
	hs.target = s
}

func (hs *hoverState) IsHovered(s *Scope) bool {
	return hs.target == s
}

func (hs *hoverState) IsInChain(s *Scope) bool {
	for cursor := hs.target; cursor != nil; cursor = cursor.parent {
		if cursor == s {
			return true
		}
	}

	return false
}

var hoverContext = CreateContext(&hoverState{})

func useHover(s *Scope) *hoverState {
	return UseContext(s, hoverContext)
}

func Hover(s *Scope) bool {
	state := useHover(s)
	return state.IsHovered(s)
}

func HoverChain(s *Scope) bool {
	state := useHover(s)
	return state.IsInChain(s)
}
