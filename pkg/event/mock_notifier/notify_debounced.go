package mock_notifier

func (n *Notifier) NotifyDebounced() {
	n.mutex.Lock()
	defer n.mutex.Unlock()
	n.Notified++
	n.send(nil)
}
