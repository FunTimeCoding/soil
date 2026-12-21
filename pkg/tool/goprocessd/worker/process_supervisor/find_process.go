package process_supervisor

import "github.com/funtimecoding/soil/pkg/tool/goprocessd/external/child_process"

func (s *Supervisor) findProcess(name string) *child_process.Process {
	for _, p := range s.snapshotProcesses() {
		if p.Name == name {
			return p
		}
	}

	return nil
}
