package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/constant"
	"github.com/funtimecoding/soil/pkg/atlassian/jira"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/system/environment"
)

func WatchedState(x context.Context) {
	console.Format(
		"%s set: %v\n",
		constant.JiraWatchedIssuesEnvironment,
		environment.Exists(constant.JiraWatchedIssuesEnvironment),
	)
	c := jira.NewEnvironment()
	defer c.Close()
	o := c.MustIssueOption(x)
	console.Format(
		"Environment client: loaded %v, keys %d\n",
		o.WatchedLoaded,
		len(o.WatchedIssues),
	)
	w := jira.NewEnvironment(jira.WithWatchedIssues())
	defer w.Close()
	p := w.MustIssueOption(x)
	console.Format(
		"Explicit option: loaded %v, keys %d\n",
		p.WatchedLoaded,
		len(p.WatchedIssues),
	)

	for _, k := range p.WatchedIssues[:min(5, len(p.WatchedIssues))] {
		console.Format("  %s\n", k)
	}
}
