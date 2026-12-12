package log_convert

import (
	"github.com/funtimecoding/soil/pkg/prometheus/loki/message"
	"time"
)

func Entry(m *message.Message) *SlimEntry {
	return &SlimEntry{
		Time:   m.Time.Format(time.RFC3339Nano),
		Labels: m.Labels,
		Line:   m.Text,
		Fields: m.Values,
	}
}
