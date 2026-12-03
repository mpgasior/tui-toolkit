package hook

type ScheduleFunc func()

func Root(schedule ScheduleFunc) *Scope {
	s := NewScope(nil)

	s.schedule = schedule
	ProvideContext(s, focusContext, &focusState{target: s})

	return s
}
