package alert_page

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/silence"
	prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/time"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/web/component/action"
	"github.com/funtimecoding/soil/pkg/web/component/badge"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
)

func silenceRow(s *silence.Silence) gomponents.Node {
	matching := badge.New(fmt.Sprintf("%d matching", s.Matching)).Quiet()

	if s.Matching == 0 {
		matching = badge.New(constant.StaleSilence).
			Color(Accent(prometheusConstant.WarningSeverity))
	}

	var ends string

	if s.End != nil {
		ends = join.Empty("ends ~", time.FormatCompact(*s.End))
	}

	return html.Tr(
		html.Td(gomponents.Text(s.Rule)),
		html.Td(gomponents.Text(s.Match)),
		html.Td(gomponents.Text(s.Author)),
		html.Td(gomponents.Text(ends)),
		html.Td(matching.Node()),
		html.Td(
			action.New(
				join.Empty(
					constant.SilencePath,
					"/",
					s.Identifier,
					constant.ExpireSuffix,
				),
				"expire",
			).Small().Node(),
		),
	)
}
