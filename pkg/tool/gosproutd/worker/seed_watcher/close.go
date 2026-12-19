package seed_watcher

func (w *Watcher) Close() {
	w.closeOnce.Do(func() { close(w.stop) })
	w.running.Wait()
}
