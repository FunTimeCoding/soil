package message

import (
	"github.com/funtimecoding/soil/pkg/prometheus/constant"
	"time"
)

func NewDecoded(
	at time.Time,
	labels map[string]string,
	text string,
	values map[string]any,
) *Message {
	result := &Message{
		Time:   at,
		Stream: labels[constant.LokiStreamLabel],
		Type:   constant.LokiTextType,
		Text:   text,
		Labels: labels,
	}

	if values != nil {
		result.Type = constant.LokiNotationType
		result.Values = values
	}

	return result
}
