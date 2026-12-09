package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/base"
	"testing"
)

func TestHeaderNamesCallerWithoutAnnounce(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	s.Server.ConnectSession(t, a.PoolName).MustCallTool(
		constant.Update,
		map[string]any{
			constant.Message: "completed",
			constant.Topic:   "milestone reached",
		},
	)
	a.CheckLive()
	assert.String(t, "milestone reached", s.Store.GetSession(a.UUID).Topic)
}

func TestUnannouncedCallerWithoutHeaderUnknown(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	assert.StringContains(
		t,
		"announce first",
		a.MustCallToolError(
			constant.Update,
			map[string]any{
				constant.Message: "completed",
				constant.Topic:   "milestone reached",
			},
		),
	)
}
