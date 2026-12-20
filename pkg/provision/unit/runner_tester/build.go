package runner_tester

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	gitConstant "github.com/funtimecoding/soil/pkg/git/constant"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/provision/constant"
	"github.com/funtimecoding/soil/pkg/provision/face"
	"github.com/funtimecoding/soil/pkg/provision/runner"
	"github.com/funtimecoding/soil/pkg/provision/types/apply_call"
	"github.com/funtimecoding/soil/pkg/provision/types/change"
	"github.com/funtimecoding/soil/pkg/provision/types/host_event"
	"github.com/funtimecoding/soil/pkg/provision/types/runner_option"
	"github.com/funtimecoding/soil/pkg/system/run"
	"path/filepath"
	"testing"
)

func build(
	t *testing.T,
	s *setup,
) *Tester {
	t.Helper()
	base := t.TempDir()
	remote := filepath.Join(base, "remote.git")
	clone := filepath.Join(base, "clone")
	c := run.New()
	c.Start(
		t.Context(),
		"git",
		"init",
		"--bare",
		"--initial-branch=main",
		remote,
	)
	c = run.New()
	c.Start(t.Context(), "git", "clone", remote, clone)
	c = run.New()
	c.Directory = clone
	c.Start(
		t.Context(),
		"git",
		"-c",
		"user.name=runner-tester",
		"-c",
		"user.email=runner-tester@localhost",
		"commit",
		"--allow-empty",
		gitConstant.MessageArgument,
		"initial",
	)
	c = run.New()
	c.Directory = clone
	c.Start(t.Context(), "git", "push", "origin", constant.RunnerBranch)
	result := &Tester{
		t:              t,
		CloneDirectory: clone,
		remote:         remote,
		Reporter:       memory.New(),
	}
	o := runner_option.Option{
		Repository:     remote,
		CloneDirectory: clone,
		CopyModes:      s.copyModes,
		ToolPath:       ".",
		ApplyFunction: func(
			x context.Context,
			parameters map[string]any,
			triggerSource string,
		) any {
			call := apply_call.New(parameters, triggerSource)
			result.mutex.Lock()
			result.applyDone = x.Done()
			result.applied = append(result.applied, call)
			result.mutex.Unlock()
			s.hold()

			return call
		},
		Registry: s.registry,
	}

	if s.pause != "" {
		result.attachPause(&o, s.pause)
	}

	if s.downstream != nil {
		o.Downstream = []face.Downstream{s.downstream}
		o.ChangeFunction = func(any) *change.Change {
			return change.New(
				[]string{"alfa"},
				[]*host_event.Event{
					host_event.New("bravo", constant.HostUpdate),
				},
			)
		}
	}

	result.Runner = runner.New(o, logger.New(t.Context()), result.Reporter)
	result.Runner.Start(t.Context())
	t.Cleanup(func() { result.Runner.Close() })

	return result
}
