package mattermost_client_tester

func (t *Tester) countAccepted() {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	t.accepted++
}
