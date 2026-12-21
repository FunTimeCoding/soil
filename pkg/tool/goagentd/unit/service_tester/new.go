package service_tester

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/goagentd/worker/agent_runner"
	"io"
	"testing"
)

func New(
	t *testing.T,
	stream func(
		context.Context,
		string,
		io.Writer,
		...string,
	) face.Stream,
	o ...Option,
) *Tester {
	t.Helper()
	p := &setup{reporter: memory.New()}

	for _, f := range o {
		f(p)
	}

	n := agent_runner.New(
		t.TempDir(),
		stream,
		logger.New(t.Context()),
		p.reporter,
	)
	n.Start(t.Context())
	t.Cleanup(n.Close)

	return &Tester{Runner: n, t: t}
}
