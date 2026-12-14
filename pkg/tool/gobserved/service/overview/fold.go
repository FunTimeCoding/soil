package overview

import (
	prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/prometheus/loki/message"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/alert_log"
)

func fold(messages []*message.Message) []*alert_log.Event {
	var result []*alert_log.Event
	seen := map[string]*alert_log.Event{}

	for _, m := range messages {
		reason := m.Labels[constant.EventReasonLabel]
		text := eventText(m.Text)
		key := join.Colon(reason, text)

		if e, okay := seen[key]; okay {
			e.Count++

			continue
		}

		e := alert_log.NewEvent(
			m.Time,
			reason,
			m.Labels[prometheusConstant.SeverityLabel],
			text,
		)
		seen[key] = e
		result = append(result, e)
	}

	return result
}
