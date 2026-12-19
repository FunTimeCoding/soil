package alert_convert

import (
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/silence"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/server"
	"time"
)

func Silence(s *silence.Silence) server.Silence {
	var start, end string

	if s.Start != nil {
		start = s.Start.Format(time.RFC3339)
	}

	if s.End != nil {
		end = s.End.Format(time.RFC3339)
	}

	result := server.Silence{
		Identifier: s.Identifier,
		State:      s.State,
		Rule:       s.Rule,
		Match:      s.Match,
		Matching:   s.Matching,
		Permanent:  s.IsPermanent(),
		Author:     s.Author,
		Comment:    s.Comment,
		Start:      start,
		End:        end,
	}

	if r := s.Remain(); r > 0 {
		result.Remaining = new(r.Round(time.Second).String())
	}

	if s.Link != "" {
		result.Link = new(s.Link)
	}

	return result
}
