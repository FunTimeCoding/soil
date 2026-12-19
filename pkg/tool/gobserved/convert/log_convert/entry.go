package log_convert

import (
	"github.com/funtimecoding/soil/pkg/prometheus/loki/message"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/server"
	"time"
)

func Entry(m *message.Message) server.LogEntry {
	result := server.LogEntry{
		Time:   m.Time.Format(time.RFC3339Nano),
		Labels: m.Labels,
	}

	if m.Text != "" {
		result.Line = new(m.Text)
	}

	if len(m.Values) > 0 {
		result.Fields = new(m.Values)
	}

	return result
}
