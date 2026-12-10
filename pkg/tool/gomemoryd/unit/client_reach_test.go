package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/client"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/unit/base"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/bearer"
	"testing"
)

func TestClientReachesGomemoryd(t *testing.T) {
	s := base.New(t)
	assert.FatalOnError(t, s.MemoryClient().Reachable(t.Context()))
}

func TestRefusedTokenIsNotReachable(t *testing.T) {
	s := base.New(t)
	c := client.New(
		locator.New(webConstant.Localhost).Insecure().Port(s.ContextServer.Port),
		bearer.New("wrong-token"),
	)
	t.Cleanup(c.Close)
	assert.Error(t, c.Reachable(t.Context()))
}
