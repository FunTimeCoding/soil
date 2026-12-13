package log_check

import (
	"github.com/funtimecoding/soil/pkg/prometheus/loki/message"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
	"time"
)

func entryMessage(v client.LogEntry) (*message.Message, error) {
	at, e := time.Parse(time.RFC3339Nano, v.Time)

	if e != nil {
		return nil, e
	}

	var text string
	var values map[string]any

	if v.Line != nil {
		text = *v.Line
	}

	if v.Fields != nil {
		values = *v.Fields
	}

	return message.NewDecoded(at, v.Labels, text, values), nil
}
