package apply_runner

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/provision/pause_store"
	"github.com/funtimecoding/soil/pkg/provision/runner"
	saltFace "github.com/funtimecoding/soil/pkg/provision/salt/face"
	"github.com/funtimecoding/soil/pkg/provision/store"
	"github.com/funtimecoding/soil/pkg/provision/types/runner_option"
	"github.com/funtimecoding/soil/pkg/tool/gosaltd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosaltd/option"
)

func New(
	o *option.Salt,
	s *store.Store,
	p *pause_store.Store,
	l *logger.Logger,
	r face.Reporter,
	registry face.ProcessRegistry,
	c saltFace.SaltClient,
	g *peer.Guard,
) *Runner {
	result := &Runner{
		store:    s,
		salt:     c,
		guard:    g,
		logger:   l,
		reporter: r,
	}
	result.keyClock = operation_clock.New(
		constant.KeySyncClock,
		result.syncKeys,
		l,
		r,
		o.KeySyncInterval).
		WithDelayedStart()
	result.provision = runner.New(
		runner_option.Option{
			Repository:      o.Repository,
			CloneDirectory:  o.CloneDirectory,
			CopyModes:       o.CopyModes,
			ToolPath:        o.SaltDirectory,
			ApplyFunction:   result.apply,
			SetupFunction:   result.awaitMaster,
			CleanupFunction: s.Cleanup,
			Registry:        registry,
			Runs:            s,
			Pauses:          p,
		},
		l,
		r,
	)

	return result
}
