package raid_log_watcher

func (w *Watcher) Close() {
	w.cancel()
	w.running.Wait()
}
