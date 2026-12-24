package server

import (
	"github.com/funtimecoding/soil/pkg/provision/generated/server"
	"github.com/funtimecoding/soil/pkg/provision/model/pause"
)

func pauseAnswer(p *pause.Pause) *server.Pause {
	if p == nil {
		return nil
	}

	return &server.Pause{Reason: p.Reason, Start: p.Start, End: p.End}
}
