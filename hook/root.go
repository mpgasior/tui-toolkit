package hook

type ScheduleFunc func()

func Root(schedule ScheduleFunc) *Scope {
	s := NewScope(nil)

	s.schedule = schedule
	s.focusMgr = &focusManager{target: s}
	s.hoverMgr = &hoverManager{}

	return s
}
