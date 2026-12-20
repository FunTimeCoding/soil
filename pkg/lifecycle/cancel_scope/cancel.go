package cancel_scope

func (l *Scope) Cancel() {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	l.ended = true

	if l.cancel != nil {
		l.cancel()
	}
}
