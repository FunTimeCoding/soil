package process_supervisor

import "github.com/funtimecoding/soil/pkg/tool/goprocessd/external/child_process"

func (s *Supervisor) setProcesses(processes []*child_process.Process) {
	s.processMutex.Lock()
	defer s.processMutex.Unlock()
	s.processes = processes
}
