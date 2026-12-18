package pause_tester

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/provision/client"
	"github.com/funtimecoding/soil/pkg/provision/mock_runner"
	"github.com/funtimecoding/soil/pkg/provision/unit/runner_tester"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/bearer"
	"testing"
)

func Client(
	t *testing.T,
	n *mock_runner.Runner,
) *client.Client {
	t.Helper()
	s := runner_tester.Mount(t, n, memory.New())
	result := client.New(
		locator.New(webConstant.Localhost).Port(s.Port).Insecure(),
		bearer.New(generativeConstant.ModelContextTestToken),
	)
	t.Cleanup(result.Close)

	return result
}
