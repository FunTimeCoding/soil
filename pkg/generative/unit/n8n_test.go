package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/generative/n8n"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"testing"
)

func TestN8nKeyReachesItsHost(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithAnswer(`{"data":[]}`),
		upstream_server.WithObject(),
	)
	c := n8n.New(locator.NewOrigin(s.URL), "n8n-key")
	t.Cleanup(c.Close)
	assert.Count(t, 0, c.Workflows(t.Context()))
	assert.String(t, "n8n-key", s.Last().Header.Get(constant.N8nTokenHeader))
}
