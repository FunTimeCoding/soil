package message

import (
	"github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/time"
)

func New(
	e []string,
	labels map[string]string,
) *Message {
	var messageType string
	result := &Message{
		Time:   time.FromUnixNanoString(e[0]),
		Stream: labels[constant.LokiStreamLabel],
		Labels: labels,
	}

	if v, okay := parseNotation(e[1]); okay {
		messageType = constant.LokiNotationType
		result.Values = v
	} else {
		messageType = constant.LokiTextType
		result.Text = e[1]
	}

	result.Type = messageType

	return result
}
