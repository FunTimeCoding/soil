package atlassian_tester

import (
	"github.com/funtimecoding/soil/pkg/atlassian/jira"
	"github.com/funtimecoding/soil/pkg/web/locator"
)

func (o *Tester) JiraClient(server string) *jira.Client {
	o.t.Helper()
	result := jira.New(
		"alfa.test",
		"alfa",
		"bravo-token",
		jira.WithBase(locator.NewOrigin(server)),
	)
	o.t.Cleanup(result.Close)

	return result
}
