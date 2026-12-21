package raid_log_watcher

func (w *Watcher) Close() {
	w.scope.Cancel()
	w.running.Wait()
}
