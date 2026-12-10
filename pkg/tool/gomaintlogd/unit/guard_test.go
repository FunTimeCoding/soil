package unit

import (
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/unit/base"
	"testing"
)

func TestGuard(t *testing.T) {
	s := base.New(t)
	c := s.ContextServer
	c.VerifyBase(t)
	c.VerifyFavicon(t)
	c.VerifyGuarded(t, "/api/entries")
	c.VerifyOpen(t, constant.DashboardPath)
	c.VerifyModelContext(t)
}
