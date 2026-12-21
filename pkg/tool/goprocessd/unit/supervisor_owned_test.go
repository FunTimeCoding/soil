package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/external/shell_environment"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/types/procfile_entry"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/unit/procfile_tester"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/worker/process_supervisor"
	"testing"
	"time"
)

func TestChildOutlivesSupervisorStartContext(t *testing.T) {
	p := procfile_tester.Write(t, "alfa: sleep 30\n")
	entries, e := procfile_entry.Parse(p)
	assert.NoError(t, e)
	s := process_supervisor.New(entries, shell_environment.New(nil), p, "")
	x, cancel := context.WithCancel(t.Context())
	s.Start(x)
	defer s.Close()
	cancel()
	time.Sleep(300 * time.Millisecond)
	assert.True(t, s.Statuses()[0].Running)
}

func TestSpawnBeforeStartIsRefused(t *testing.T) {
	p := procfile_tester.Write(t, "alfa: sleep 30\n")
	entries, e := procfile_entry.Parse(p)
	assert.NoError(t, e)
	s := process_supervisor.New(entries, shell_environment.New(nil), p, "")
	defer s.Close()
	assert.True(t, unavailable.Is(s.StartProcess("alfa")))
}
