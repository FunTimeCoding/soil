package memory

import "github.com/funtimecoding/soil/pkg/errors/types/reported_event"

func (m *Memory) record(v *reported_event.Event) string {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	m.events = append(m.events, v)

	return m.identifier()
}
