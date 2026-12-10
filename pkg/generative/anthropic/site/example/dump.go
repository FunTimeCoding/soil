package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/generative/anthropic/site"
)

func Dump() {
	x := context.Background()
	s := site.New(x)
	defer s.Close()
	r := s.ReadUsage(x)

	if r == nil {
		console.Line("no usage data")

		return
	}

	if r.SessionSeen {
		console.Format(
			"Session %d%%  resets %s\n",
			r.SessionPercent,
			r.SessionReset,
		)
	}

	console.Format(
		"Weekly  %d%%  resets %s\n",
		r.WeeklyAllPercent,
		r.WeeklyAllReset,
	)

	if r.FableSeen {
		console.Format(
			"Fable   %d%%  resets %s\n",
			r.FablePercent,
			r.FableReset,
		)
	}
}
