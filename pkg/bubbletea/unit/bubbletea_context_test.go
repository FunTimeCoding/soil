package unit

import (
	"charm.land/bubbletea/v2"
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/bubbletea"
	"github.com/funtimecoding/soil/pkg/bubbletea/model/monitor"
	"github.com/funtimecoding/soil/pkg/bubbletea/unit/idle_model"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/tool/gomonitord/client/mock_client"
	"io"
	"testing"
	"time"
)

func TestCancelledContextEndsProgram(t *testing.T) {
	x, cancel := context.WithCancel(t.Context())
	p := tea.NewProgram(
		idle_model.New(),
		tea.WithContext(x),
		tea.WithInput(nil),
		tea.WithOutput(io.Discard),
	)
	ended := make(chan struct{})
	go func() {
		bubbletea.RunProgram(p)
		close(ended)
	}()
	time.Sleep(100 * time.Millisecond)
	cancel()

	select {
	case <-ended:
	case <-time.After(2 * time.Second):
		t.Fatal("the program outlived its context")
	}
}

func TestMonitorClaimsFollowItsContext(t *testing.T) {
	c := mock_client.New()
	x, cancel := context.WithCancel(t.Context())
	cancel()
	m := monitor.New(x, true, true, c, nil, "alfa", "bravo", memory.New())
	m.Init()
	time.Sleep(100 * time.Millisecond)
	m.Close()
	assert.Integer(t, 0, c.Listens)
}
