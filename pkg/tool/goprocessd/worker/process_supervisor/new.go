package process_supervisor

import (
	"github.com/funtimecoding/soil/pkg/lifecycle/cancel_scope"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/external/child_process"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/external/shell_environment"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/types/procfile_entry"
)

func New(
	entries []procfile_entry.Entry,
	env *shell_environment.Environment,
	procfilePath string,
	envrcPath string,
) *Supervisor {
	maxNameWidth := 0

	for _, entry := range entries {
		if len(entry.Name) > maxNameWidth {
			maxNameWidth = len(entry.Name)
		}
	}

	processes := make([]*child_process.Process, len(entries))

	for i, entry := range entries {
		processes[i] = child_process.New(
			entry.Name,
			entry.Command,
			i,
			maxNameWidth,
		)
	}

	return &Supervisor{
		processes:    processes,
		maxNameWidth: maxNameWidth,
		environment:  env,
		procfilePath: procfilePath,
		envrcPath:    envrcPath,
		allDone:      make(chan struct{}, 1),
		scope:        cancel_scope.New(),
	}
}
