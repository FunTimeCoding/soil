package cancel_scope

import "context"

func (l *Scope) Open(x context.Context) context.Context {
	l.mutex.Lock()
	defer l.mutex.Unlock()

	if l.context != nil {
		return l.context
	}

	l.context, l.cancel = context.WithCancel(x)

	if l.ended {
		l.cancel()
	}

	return l.context
}
