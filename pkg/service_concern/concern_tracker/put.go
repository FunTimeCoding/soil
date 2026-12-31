package concern_tracker

import "github.com/funtimecoding/soil/pkg/service_concern/concern"

func (t *Tracker) Put(
	kind string,
	source string,
	concerns []*concern.Concern,
) {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	k := t.kind(kind)
	k.Concerns[source] = concerns
	k.Loaded[source] = true
	delete(k.Reasons, source)
}
