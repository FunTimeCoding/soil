package postgres_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/inventory"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/telemetry/mock_recorder"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/daemon"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/external/dump_program"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/option"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/types/postgres_instance"
	"github.com/funtimecoding/soil/pkg/web"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
)

func (o *Tester) Serve(
	container string,
	i *postgres_instance.Instance,
	directory string,
) (*client.ClientWithResponses, *memory.Memory) {
	o.t.Helper()
	p := option.New()
	p.Inventory = inventory.New[postgres_instance.Instance](*i)
	p.BackupDirectory = directory
	p.Dump = dump_program.New(
		"podman",
		"exec",
		"--env",
		constant.PasswordEnvironment,
		"--env",
		constant.ApplicationNameEnvironment,
		container,
	)
	s := model_context_server.New(
		o.t,
		&p.Web,
		model_context_server.WithAuthentication(),
	)
	d := daemon.New(
		p,
		logger.New(o.t.Context()),
		memory.New(),
		mock_recorder.New(),
	)
	r := memory.New()
	s.Mount(d)
	result, e := client.NewClientWithResponses(
		s.Address(webConstant.RootPath),
		client.WithHTTPClient(s.Client()),
		client.WithRequestEditorFn(
			web.BearerEditor(generativeConstant.ModelContextTestToken),
		),
	)
	assert.NoError(o.t, e)

	return result, r
}
