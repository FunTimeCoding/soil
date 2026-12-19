package socket_watcher

func (w *Watcher) root(identifier string) (string, bool) {
	w.mutex.Lock()
	defer w.mutex.Unlock()
	result, okay := w.index[identifier]

	return result, okay
}
