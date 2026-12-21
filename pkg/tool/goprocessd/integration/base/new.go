package base

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/unix_socket"
	"github.com/funtimecoding/soil/pkg/telemetry/mock_recorder"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/client"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/daemon"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/domain/control_socket"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/option"
	"github.com/funtimecoding/soil/pkg/web/guard"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func New(
	t *testing.T,
	procfileContent string,
	envrcContent string,
) *Tester {
	t.Helper()
	directory := t.TempDir()
	o := option.New()
	o.ProcfilePath = filepath.Join(directory, "Procfile")
	o.EnvrcPath = filepath.Join(directory, ".envrc")
	o.Home = system.Home()
	errors.Panic(os.WriteFile(o.ProcfilePath, []byte(procfileContent), 0644))
	errors.Panic(os.WriteFile(o.EnvrcPath, []byte(envrcContent), 0755))
	r := memory.New()
	d := daemon.New(o, logger.New(t.Context()), r, mock_recorder.New())
	m := http.NewServeMux()
	d.MountLocal(guard.New(m, nil))
	l := unix_socket.Listen(control_socket.Path(o.Home, o.ProcfilePath))
	h := &http.Server{Handler: m}
	go func() { errors.PanicServeFail(h.Serve(l)) }()
	workers := d.Workers()

	for _, w := range workers {
		w.Start(t.Context())
	}

	time.Sleep(100 * time.Millisecond)
	c := client.NewLocal(o.Home, o.ProcfilePath)
	t.Cleanup(
		func() {
			c.Close()
			errors.Log(h.Close())

			for _, w := range workers {
				w.Close()
			}

			d.Close()
		},
	)

	return &Tester{
		t:            t,
		Client:       c,
		Directory:    directory,
		ProcfilePath: o.ProcfilePath,
		EnvrcPath:    o.EnvrcPath,
	}
}
