package alert_page

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/web/component/action"
	"maragu.dev/gomponents"
)

func silenceButtons(fingerprint string) []gomponents.Node {
	path := join.Empty(DetailPath(fingerprint), constant.SilencePath)
	var result []gomponents.Node

	for _, d := range constant.SilenceSpans {
		result = append(
			result,
			action.New(path, join.Space("silence", spanLabel(d))).
				Small().
				Hidden(constant.SpanField, d.String()).
				Node(),
		)
	}

	return result
}
