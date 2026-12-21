package navigation_tracker

func (w *Tracker) Mark(context string) int {
	w.mutex.Lock()
	defer w.mutex.Unlock()

	return w.started[context]
}
