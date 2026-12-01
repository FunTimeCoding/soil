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

func (o *Tester) Subscribe(s *base.Server) (<-chan Event, func()) {
	o.t.Helper()
	r, e := s.UnsignedRequester(o.t).Exchange(
		s.Target("/event?subscribe=roster,activity,summary"),
	)
	assert.FatalOnError(o.t, e)
	events := make(chan Event, 10)
	go func() {
		scanner := bufio.NewScanner(r.Body)
		var name string
		var lines []string

		for scanner.Scan() {
			line := scanner.Text()

			if strings.HasPrefix(line, "event: ") {
				name = strings.TrimPrefix(line, "event: ")
				lines = nil
			} else if strings.HasPrefix(
				line,
				constant.StreamPayloadPrefix,
			) {
				lines = append(
					lines,
					strings.TrimPrefix(line, constant.StreamPayloadPrefix),
				)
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
