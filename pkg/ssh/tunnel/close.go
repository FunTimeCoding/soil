package tunnel

func (t *Tunnel) Close() {
	t.scope.Cancel()
	t.group.Wait()
}
