package cancel_scope

import "context"

func (l *Scope) Context() (context.Context, bool) {
	l.mutex.Lock()
	defer l.mutex.Unlock()

	if l.context == nil || l.ended {
		return nil, false
	}

	return l.context, true
}
