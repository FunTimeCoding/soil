package navigation_tracker

func (w *Tracker) Locator(context string) string {
	w.mutex.Lock()
	defer w.mutex.Unlock()

	return w.locators[context]
}
