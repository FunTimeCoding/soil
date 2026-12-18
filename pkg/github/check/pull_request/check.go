package pull_request

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	consoleConstant "github.com/funtimecoding/soil/pkg/console/constant"
	"github.com/funtimecoding/soil/pkg/github/check/pull_request/option"
	"github.com/funtimecoding/soil/pkg/github/constant"
	"github.com/funtimecoding/soil/pkg/github/face"
	"github.com/funtimecoding/soil/pkg/monitor"
	monitorConstant "github.com/funtimecoding/soil/pkg/monitor/constant"
)

func Check(
	x context.Context,
	o *option.Request,
	c face.GitHubClient,
) {
	owner := c.MustUser(x).Name
	elements := collect(x, c, owner)

	if o.Notation {
		printNotation(elements, o)

		return
	}

	if o.Verbose {
		console.Format("Owner: %s\n", owner)
	}

	f := constant.Format.Copy().Tag(consoleConstant.TagTimestamp)

	for _, e := range elements {
		console.Line(e.Format(f))
	}

	if len(elements) == 0 {
		monitor.NoRelevant(monitorConstant.GoGitHubPullRequest.Plural)
	}
}
