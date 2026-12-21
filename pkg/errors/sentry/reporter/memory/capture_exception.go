package memory

import "github.com/funtimecoding/soil/pkg/errors/types/reported_event"

func (m *Memory) CaptureException(e error) string {
	return m.record(reported_event.New(e))
}
