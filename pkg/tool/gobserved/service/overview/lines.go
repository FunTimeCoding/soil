package overview

import (
	"github.com/funtimecoding/soil/pkg/prometheus/loki/message"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/alert_log"
	"log/slog"
)

func lines(messages []*message.Message) []*alert_log.Line {
	var result []*alert_log.Line

	for _, m := range messages {
		level, _ := m.Values[slog.LevelKey].(string)
		text, structured := m.Values[slog.MessageKey].(string)

		if !structured {
			text = m.Text
		}

		result = append(result, alert_log.NewLine(m.Time, level, text))
	}

	return result
}
