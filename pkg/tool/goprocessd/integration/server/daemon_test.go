package server

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/telemetry/mock_recorder"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/daemon"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/external/shell_environment"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/option"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/types/procfile_entry"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/worker/process_supervisor"
	"go.uber.org/goleak"
	"os"
	"path/filepath"
	"testing"
)

func TestDaemonLeavesNothingRunning(t *testing.T) {
	directory := t.TempDir()
	o := option.New()
	o.ProcfilePath = filepath.Join(directory, "Procfile")
	o.EnvrcPath = filepath.Join(directory, ".envrc")
	errors.Panic(
		os.WriteFile(
			o.ProcfilePath,
			[]byte("alfa: sleep 60\nbravo: sleep 60\n"),
			0644,
		),
	)
	before := goleak.IgnoreCurrent()
	d := daemon.New(
		o,
		logger.New(t.Context()),
		memory.New(),
		mock_recorder.New(),
	)
	workers := d.Workers()

	for _, w := range workers {
		w.Start(t.Context())
	}

	for _, w := range workers {
		w.Close()
	}

	d.Close()
	goleak.VerifyNone(t, before)
}

func TestProcessDroppedOnReloadLeavesNothingRunning(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "Procfile")
	errors.Panic(
		os.WriteFile(path, []byte("alfa: sleep 60\nbravo: sleep 60\n"), 0644),
	)
	entries, e := procfile_entry.Parse(path)
	errors.Panic(e)
	before := goleak.IgnoreCurrent()
	s := process_supervisor.New(
		entries,
		shell_environment.New(os.Environ()),
		path,
		filepath.Join(directory, ".envrc"),
	)
	s.Start(t.Context())
	errors.Panic(os.WriteFile(path, []byte("alfa: sleep 60\n"), 0644))
	errors.Panic(s.ReloadProcfile())
	s.Close()
	goleak.VerifyNone(t, before)
}
