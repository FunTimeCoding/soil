package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/delivery_tester"
	"testing"
)

func TestReleaseReachesAnotherSession(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	b := s.NewSession()
	a.Announce("temporary work")
	b.Announce("watching")
	b.CheckLive()
	a.Client.MustCallTool(constant.Release, map[string]any{})
	r := b.CheckLive()
	releases := delivery_tester.ClientKindEntries(
		r.Entries,
		constant.QueueSessionRelease,
	)
	assert.True(t, len(releases) > 0)
	assert.StringContains(t, a.Name(), releases[0].Body)
}

func TestReleaseHistoryEvent(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	b := s.NewSession()
	a.Announce("observer")
	b.Announce("departing")
	b.Client.MustCallTool(constant.Release, map[string]any{})
	h := a.Client.MustCallTool(constant.History, map[string]any{})
	assert.StringContains(t, b.Name(), h)
	assert.StringContains(t, "left", h)
}
