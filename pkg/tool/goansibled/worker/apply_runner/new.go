package apply_runner

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/provision/pause_store"
	"github.com/funtimecoding/soil/pkg/provision/runner"
	provisionStore "github.com/funtimecoding/soil/pkg/provision/store"
	"github.com/funtimecoding/soil/pkg/provision/types/runner_option"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/option"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/store"
)

func New(
	o *option.Ansible,
	s *provisionStore.Store,
	p *pause_store.Store,
	v *store.Store,
	l *logger.Logger,
	r face.Reporter,
	registry face.ProcessRegistry,
) *Runner {
	result := &Runner{
		store:            s,
		events:           v,
		playbook:         o.Playbook,
		site:             o.Site,
		tenant:           o.Tenant,
		cloneDirectory:   o.CloneDirectory,
		ansibleDirectory: o.AnsibleDirectory,
		logger:           l,
		reporter:         r,
		registry:         registry,
	}
	result.provision = runner.New(
		runner_option.Option{
			Repository:          o.Repository,
			CloneDirectory:      o.CloneDirectory,
			CopyModes:           o.CopyModes,
			ToolPath:            o.AnsibleDirectory,
			ApplyFunction:       result.apply,
			HostCommandFunction: result.hostCommandRun,
			CleanupFunction:     result.cleanup,
			Registry:            registry,
			Runs:                s,
			Pauses:              p,
		},
		l,
		r,
	)

	return result
}
