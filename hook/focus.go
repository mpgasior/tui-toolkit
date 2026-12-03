package hook

type focusState struct {
	target *Scope
}

func (fs *focusState) SetFocus(s *Scope) {
	fs.target = s
}

func (fs *focusState) IsFocused(s *Scope) bool {
	return fs.target == s
}

func (fs *focusState) IsInChain(s *Scope) bool {
	for cursor := fs.target; cursor != nil; cursor = cursor.parent {
		if cursor == s {
			return true
		}
	}

	return false
}

var focusContext = CreateContext[*focusState](&focusState{})

func useFocus(s *Scope) *focusState {
	return UseContext(s, focusContext)
}

func Focus(s *Scope) (focused bool, setFocus func()) {
	state := useFocus(s)
	setFocus = func() {
		state.SetFocus(s)
	}

	return state.IsFocused(s), setFocus
}

type FocusChildFunc func(id string)

func FocusChild(s *Scope) FocusChildFunc {
	return func(id string) {
		if child, ok := s.children[id]; ok {
			state := useFocus(s)
			state.SetFocus(child)
		}
	}
}
