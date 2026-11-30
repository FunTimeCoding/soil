package pull_request

import (
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/github/check/pull_request/option"
	"github.com/funtimecoding/soil/pkg/github/constant"
	"github.com/funtimecoding/soil/pkg/github/pull_request"
	monitorConstant "github.com/funtimecoding/soil/pkg/monitor/constant"
	"github.com/funtimecoding/soil/pkg/monitor/report"
)

func printNotation(
	v []*pull_request.Request,
	o *option.Request,
) {
	r := report.New()

	for _, e := range report.Trim(
		v,
		r,
		o.All,
		monitorConstant.GoGitHubPullRequest,
	) {
		r.AddItem(
			monitorConstant.GoGitHubPullRequest,
			e.MonitorIdentifier,
			soil.Warning,
			e.Format(constant.NotationFormat),
			e.Raw.GetHTMLURL(),
			&e.Update,
		)
	}

	r.Print()
}
