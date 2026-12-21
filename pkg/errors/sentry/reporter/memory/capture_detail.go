package memory

import "github.com/funtimecoding/soil/pkg/errors/types/reported_event"

func (m *Memory) CaptureDetail(
	e error,
	_ string,
	detail map[string]any,
) string {
	v := reported_event.New(e)
	v.Context = detail

	return m.record(v)
}
