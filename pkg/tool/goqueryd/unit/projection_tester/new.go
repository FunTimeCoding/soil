package projection_tester

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/client/document_projection"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/face"
	"testing"
)

func New(
	t *testing.T,
	c face.Client,
) *Tester {
	t.Helper()
	g := peer.New(
		constant.Identity.Name(),
		c.Address(),
		c,
		logger.New(t.Context()),
		memory.New(),
	)
	t.Cleanup(g.Close)

	return &Tester{
		projection: document_projection.New(c, g, "notes", "alfa-note"),
		t:          t,
	}
}
