package log_check

import (
	"github.com/funtimecoding/soil/pkg/prometheus/loki/message"
	"github.com/funtimecoding/soil/pkg/terminal"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
)

func printBody(
	v []*message.Message,
	t *terminal.Terminal,
) {
	for _, m := range v {
		if body := m.Value(webConstant.TelemetryBody); body != "" {
			t.Line(body)
		}
	}
}
