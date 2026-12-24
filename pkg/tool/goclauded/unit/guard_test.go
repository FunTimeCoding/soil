package unit

import (
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/base"
	"testing"
)

func TestGuard(t *testing.T) {
	s := base.New(t)
	c := s.ContextServer
	c.VerifyBase(t)
	c.VerifyFavicon(t)
	c.VerifyGuarded(t, "/api/sessions")
	c.VerifyGuarded(t, "/api/status")
	c.VerifyGuarded(t, "/api/channel")
	c.VerifyGuarded(t, "/api/channel/callsign")
	c.VerifyGuarded(t, "/api/permissions")
	c.VerifyOpen(t, constant.DashboardPath)
	c.VerifyOpen(t, constant.StatusPath)
	c.VerifyOpen(t, constant.PermissionsPath)
	c.VerifyOpen(t, constant.DecisionSessionsPath)
	c.VerifyOpen(t, constant.DecisionCountersPath)
	c.VerifyOpen(t, "/event")
	c.VerifyModelContext(t)
}
