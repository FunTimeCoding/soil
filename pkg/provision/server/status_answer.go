package server

import (
	"github.com/funtimecoding/soil/pkg/provision/generated/server"
	"github.com/funtimecoding/soil/pkg/provision/types/status"
)

func statusAnswer(s *status.Status) server.Status {
	result := server.Status{
		Pause:   pauseAnswer(s.Pause),
		Head:    s.Head,
		Running: s.Running,
		Queued:  s.Queued,
	}

	if s.Last != nil {
		result.Last = &server.LastRun{
			Identifier:    int(s.Last.Identifier),
			CreateTime:    s.Last.CreateTime,
			Scope:         s.Last.Scope,
			TriggerSource: s.Last.TriggerSource,
			Status:        s.Last.Status,
		}
	}

	return result
}
