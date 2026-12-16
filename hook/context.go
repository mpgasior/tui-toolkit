package hook

type contextRefs map[any]any

type Context[T any] struct {
	key        any
	defaultVal T
}

func CreateContext[T any](defaultVal T) *Context[T] {
	return &Context[T]{
		key:        new(int),
		defaultVal: defaultVal,
	}
}

func ProvideContext[T any](s *Scope, ctx *Context[T], val T) {
	if s == nil {
		return
	}
	s.contextRefs[ctx.key] = val
}

func UseContext[T any](s *Scope, ctx *Context[T]) T {
	if s == nil {
		var zero T
		return zero
	}

	for cur := s; cur != nil; cur = cur.parent {
		if v, ok := cur.contextRefs[ctx.key]; ok {
			return v.(T)
		}
	}

	return ctx.defaultVal
}
