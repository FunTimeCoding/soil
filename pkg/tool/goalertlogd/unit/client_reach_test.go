package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goalertlogd/client"
	"github.com/funtimecoding/soil/pkg/tool/goalertlogd/unit/base"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/bearer"
	"testing"
)

func TestClientReachesGoalertlogd(t *testing.T) {
	s := base.New(t)
	s.SeedAlerts()
	assert.FatalOnError(t, s.AlertClient().Reachable(t.Context()))
}

func TestRefusedTokenIsNotReachable(t *testing.T) {
	s := base.New(t)
	s.SeedAlerts()
	c := client.New(
		locator.New(webConstant.Localhost).Insecure().Port(s.Served().Port),
		bearer.New("wrong-token"),
	)
	t.Cleanup(c.Close)
	assert.True(t, c.Reachable(t.Context()) != nil)
}
