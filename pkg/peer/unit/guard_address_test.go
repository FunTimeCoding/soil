package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/peer/unit/switchable_peer"
	"testing"
)

func TestGuardWithoutAddressReadsItsPeerWhenAsked(t *testing.T) {
	p := switchable_peer.New()
	g := peer.New("alfa", "", p, logger.New(t.Context()), memory.New())
	defer g.Close()
	assert.String(t, "", g.Address())
	p.Move("alfa.example:9222")
	assert.String(t, "alfa.example:9222", g.Address())
}

func TestGuardKeepsAddressItWasGiven(t *testing.T) {
	p := switchable_peer.New()
	p.Move("bravo.example:9222")
	g := peer.New(
		"alfa",
		"alfa.example:9222",
		p,
		logger.New(t.Context()),
		memory.New(),
	)
	defer g.Close()
	assert.String(t, "alfa.example:9222", g.Address())
}
