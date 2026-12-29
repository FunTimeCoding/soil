package atlassian_tester

import (
	"github.com/funtimecoding/soil/pkg/atlassian/confluence"
	"github.com/funtimecoding/soil/pkg/web/locator"
)

func (o *Tester) ConfluenceClient(server string) *confluence.Client {
	o.t.Helper()
	result := confluence.New(
		"alfa.test",
		"alfa",
		"bravo-token",
		confluence.WithBase(locator.NewOrigin(server)),
	)
	o.t.Cleanup(result.Close)

	return result
}
