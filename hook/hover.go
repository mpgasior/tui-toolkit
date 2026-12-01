package hook

type hoverManager struct {
	target *Scope
}

func (fm *hoverManager) SetHover(s *Scope) {
	fm.target = s
}

func (fm *hoverManager) IsHovered(s *Scope) bool {
	return fm.target == s
}

func (fm *hoverManager) IsInChain(s *Scope) bool {
	for cursor := fm.target; cursor != nil; cursor = cursor.parent {
		if cursor == s {
			return true
		}
	}

	return false
}

func Hover(s *Scope) bool {
	hover := s.hoverMgr.IsHovered(s)
	return hover
}

func HoverChain(s *Scope) bool {
	hover := s.hoverMgr.IsInChain(s)
	return hover
}
