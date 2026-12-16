package unit

import (
	"github.com/funtimecoding/soil/pkg/tool/goalertlogd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goalertlogd/unit/base"
	"testing"
)

func TestGuard(t *testing.T) {
	s := base.New(t)
	s.SeedAlerts()
	c := s.Served()
	c.VerifyBase(t)
	c.VerifyFavicon(t)
	c.VerifyGuarded(t, constant.AlertFeedPath)
	c.VerifyGuarded(t, "/api/status")
	c.VerifyOpen(t, constant.DashboardPath)
	c.VerifyOpen(t, constant.AlertsPath)
	c.VerifyModelContext(t)
}
