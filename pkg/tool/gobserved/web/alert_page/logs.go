package alert_page

import (
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/alert_log"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
)

func Logs(l *alert_log.Logs) gomponents.Node {
	if !l.Named && !l.Pod {
		return absent(constant.AlertLogsUnnamed)
	}

	var nodes []gomponents.Node

	if l.Named {
		var rows []gomponents.Node

		for _, e := range l.Events {
			rows = append(rows, eventRow(e))
		}

		nodes = append(
			nodes,
			logSection(
				constant.AlertEventsTitle,
				rows,
				constant.AlertEventsEmpty,
			),
		)
	}

	if l.Pod {
		var rows []gomponents.Node

		for _, v := range l.Lines {
			rows = append(rows, lineRow(v))
		}

		nodes = append(
			nodes,
			logSection(constant.AlertLinesTitle, rows, constant.AlertLinesEmpty),
		)
	}

	return html.Div(nodes...)
}
