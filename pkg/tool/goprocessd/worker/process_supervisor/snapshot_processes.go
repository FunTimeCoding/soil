package process_supervisor

import "github.com/funtimecoding/soil/pkg/tool/goprocessd/external/child_process"

func (s *Supervisor) snapshotProcesses() []*child_process.Process {
	s.processMutex.RLock()
	defer s.processMutex.RUnlock()
	result := make([]*child_process.Process, len(s.processes))
	copy(result, s.processes)

	return result
}
