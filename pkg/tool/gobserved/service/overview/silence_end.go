package overview

import (
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/silence"
	"time"
)

func silenceEnd(s *silence.Silence) time.Time {
	if s.End == nil {
		return time.Time{}
	}

	return *s.End
}
