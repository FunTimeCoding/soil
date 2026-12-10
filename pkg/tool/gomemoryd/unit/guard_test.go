package unit

import (
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/unit/base"
	"testing"
)

func TestGuard(t *testing.T) {
	s := base.New(t)
	c := s.ContextServer
	c.VerifyBase(t)
	c.VerifyFavicon(t)
	c.VerifyGuarded(t, "/api/memories")
	c.VerifyOpen(t, constant.DashboardPath)
	c.VerifyModelContext(t)
}
