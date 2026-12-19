package socket_watcher

func (w *Watcher) WatchingRoot(root string) bool {
	_, okay := w.root(root)

	return okay
}
