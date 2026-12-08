package notifier

func (n *Notifier) NotifyDebounced() {
	n.send(nil)
}
