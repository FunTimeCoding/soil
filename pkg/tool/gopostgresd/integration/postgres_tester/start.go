package postgres_tester

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/run"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/types/postgres_instance"
	"strconv"
	"time"
)

func (o *Tester) Start(directory string) (string, *postgres_instance.Instance) {
	o.t.Helper()
	port, l := system.ClaimPort()
	assert.NoError(o.t, l.Close())
	container := fmt.Sprintf("gopostgresd-backup-%d", port)
	i := postgres_instance.Instance{
		Name:     "alfa",
		Host:     "127.0.0.1",
		Port:     port,
		Database: "alfa",
		User:     "alfa",
		Password: "alfa",
	}
	r := run.New().NoPanic()
	r.Start(
		o.t.Context(),
		"podman",
		"run",
		"--detach",
		"--rm",
		"--name",
		container,
		"--env",
		"POSTGRES_USER=alfa",
		"--env",
		"POSTGRES_PASSWORD=alfa",
		"--env",
		"POSTGRES_DB=alfa",
		"--publish",
		fmt.Sprintf("127.0.0.1:%d:%d", port, port),
		"--volume",
		fmt.Sprintf("%s:%s", directory, directory),
		"docker.io/library/postgres:16",
		"-p",
		strconv.Itoa(port),
	)
	assert.NoError(o.t, r.Error)
	o.t.Cleanup(
		func() {
			remove := run.New().NoPanic()
			remove.Start(
				context.WithoutCancel(o.t.Context()),
				"podman",
				"rm",
				"--force",
				"--volumes",
				container,
			)
			assert.NoError(o.t, remove.Error)
		},
	)
	deadline := time.Now().Add(time.Minute)

	for {
		ready := run.New().NoPanic()
		ready.Start(
			o.t.Context(),
			"podman",
			"exec",
			container,
			"pg_isready",
			"--host",
			i.Host,
			"--port",
			strconv.Itoa(port),
		)

		if ready.Error == nil {
			return container, &i
		}

		if time.Now().After(deadline) {
			o.t.Fatalf("postgres not ready: %v", ready.Error)
		}

		time.Sleep(200 * time.Millisecond)
	}
}
