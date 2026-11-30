package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/unit/service_tester"
	"testing"
)

func TestUnavailableDiscordClosesGuard(t *testing.T) {
	o := service_tester.New(t)
	s := o.Service()
	o.Discord.Failure = unavailable.Format("discord maintenance")
	_, e := s.Guilds(t.Context())
	assert.True(t, unavailable.Is(e))
	o.Discord.Failure = nil
	_, f := s.Guilds(t.Context())
	assert.True(t, unavailable.Is(f))
	assert.Count(t, 0, o.Reporter.Events())
}

func TestQuietRefusalLeavesGuardOpen(t *testing.T) {
	o := service_tester.New(t)
	s := o.Service()
	e := s.React(t.Context(), 5, 9, "👍")
	assert.True(t, not_found.Is(e))
	m, f := s.Post(t.Context(), 5, "hello")
	assert.FatalOnError(t, f)
	assert.String(t, "hello", m.Content)
	assert.Count(t, 0, o.Reporter.Events())
}
