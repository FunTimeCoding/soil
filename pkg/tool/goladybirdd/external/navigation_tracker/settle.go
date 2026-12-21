package navigation_tracker

func (w *Tracker) Settle(context string) bool {
	return w.wait(func() bool { return !w.open[context] }, w.limit)
}
