package silence_check

import (
	soil "github.com/funtimecoding/soil/pkg/constant"
	monitorConstant "github.com/funtimecoding/soil/pkg/monitor/constant"
	"github.com/funtimecoding/soil/pkg/monitor/report"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gobserve/silence_check/option"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
	"time"
)

func printNotation(
	v []client.Silence,
	o *option.Silence,
	t *terminal.Terminal,
) {
	r := report.New()

	for _, e := range report.Trim(v, r, o.All, monitorConstant.GoSilence) {
		var link string

		if e.Link != nil {
			link = *e.Link
		}

		var start *time.Time

		if s, f := time.Parse(time.RFC3339, e.Start); f == nil {
			start = &s
		}

		r.AddItem(
			monitorConstant.GoSilence,
			monitorConstant.GoSilence.StringIdentifier(e.Identifier),
			soil.Warning,
			e.Rule,
			link,
			start,
		)
	}

	t.Line(r.Encode())
}
