package process_supervisor

import (
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/types/status"
	"time"
)

func (s *Supervisor) Statuses() []*status.Status {
	processes := s.snapshotProcesses()
	result := make([]*status.Status, len(processes))

	for i, p := range processes {
		started := ""

		if at := p.StartedAt(); !at.IsZero() {
			started = at.Format(time.RFC3339)
		}

		result[i] = status.New(p.Name, p.Command, p.Running(), started)
	}

	return result
}
