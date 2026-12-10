package issue

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/console/age_scale"
	consoleConstant "github.com/funtimecoding/soil/pkg/console/constant"
	"github.com/funtimecoding/soil/pkg/errors/constant"
	"github.com/funtimecoding/soil/pkg/errors/sentry/check/issue/option"
	"github.com/funtimecoding/soil/pkg/errors/sentry/face"
	"github.com/funtimecoding/soil/pkg/monitor"
	monitorConstant "github.com/funtimecoding/soil/pkg/monitor/constant"
)

func Check(
	o *option.Issue,
	c face.SentryClient,
) {
	x := context.Background()
	elements := c.MustIssuesSimple(x, o.Organization, o.Projects, o.Verbose)

	if o.Notation {
		printNotation(elements, o)

		return
	}

	f := constant.Format

	if o.Copyable {
		f.Tag(consoleConstant.TagCopyable)
	}

	scale := age_scale.Default(elements...)

	for _, e := range elements {
		scale.Set(e)
		fmt.Println(e.Format(f))
	}

	if len(elements) == 0 {
		monitor.NoRelevant(monitorConstant.GoSentry.Plural)
	}
}
