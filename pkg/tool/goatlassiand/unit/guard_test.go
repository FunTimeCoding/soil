package unit

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/unit/base"
	"testing"
)

func TestGuard(t *testing.T) {
	s := base.New(t)
	c := s.ContextServer
	c.VerifyBase(t)
	c.VerifyFavicon(t)
	c.VerifyOpen(t, constant.PlatePath)
	c.VerifyOpen(t, "/event")
	c.VerifyModelContext(t)
}
