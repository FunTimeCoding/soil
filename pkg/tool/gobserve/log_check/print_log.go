package log_check

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/console/status"
	"github.com/funtimecoding/soil/pkg/console/status/option"
	prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/prometheus/loki/message"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/terminal"
	timeConstant "github.com/funtimecoding/soil/pkg/time/constant"
)

func printLog(
	v []*message.Message,
	t *terminal.Terminal,
	f *option.Format,
) {
	spanned := namespaces(v)
	mixed := len(spanned) > 1

	for _, m := range v {
		s := status.New(f).String(m.Time.Format(timeConstant.DateMinute))

		if mixed {
			s.String(m.Labels[prometheusConstant.NamespaceLabel])
		}

		t.Line(s.String(formatContent(m, f)).String(m.Stream).Format())
	}

	if mixed {
		t.Line(
			fmt.Sprintf(
				"from %s - narrow with --%s",
				join.CommaSpace(spanned),
				prometheusConstant.NamespaceLabel,
			),
		)
	}
}
