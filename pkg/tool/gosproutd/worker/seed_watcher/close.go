package seed_watcher

func (w *Watcher) Close() {
	w.scope.Cancel()
	w.running.Wait()
}
