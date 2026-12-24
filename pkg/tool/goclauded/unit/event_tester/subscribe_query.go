package event_tester

import (
	"bufio"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/base"
	"strings"
)

func (o *Tester) SubscribeQuery(
	s *base.Server,
	query string,
) (<-chan Event, func()) {
	o.t.Helper()
	r, e := s.ContextServer.UnsignedRequester(o.t).Exchange(
		o.t.Context(),
		s.ContextServer.Target(join.Empty("/event?", query)),
	)
	assert.NoError(o.t, e)
	events := make(chan Event, 10)
	go func() {
		scanner := bufio.NewScanner(r.Body)
		var name string
		var lines []string

		for scanner.Scan() {
			line := scanner.Text()

			if after, okay := strings.CutPrefix(line, "event: "); okay {
				name = after
				lines = nil
			} else if after, okay := strings.CutPrefix(
				line,
				constant.StreamPayloadPrefix,
			); okay {
				lines = append(lines, after)
			} else if line == "" && name != "" {
				events <- Event{Name: name, Payload: join.NewLine(lines)}
				name = ""
				lines = nil
			}
		}

		close(events)
	}()

	return events, func() { errors.PanicClose(r.Body) }
}
