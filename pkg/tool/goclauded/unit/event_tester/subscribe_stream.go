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

func (o *Tester) SubscribeStream(
	s *base.Server,
	name string,
	kinds string,
) (<-chan Event, func()) {
	o.t.Helper()
	response, e := s.ContextServer.Requester(o.t).Exchange(
		o.t.Context(),
		s.ContextServer.Target(constant.EventStreamPath).
			WithParameter(constant.Subscriber, name).
			WithParameter(constant.Kinds, kinds),
	)
	assert.FatalOnError(o.t, e)
	events := make(chan Event, 50)
	go func() {
		scanner := bufio.NewScanner(response.Body)
		var identifier string
		var name string
		var lines []string

		for scanner.Scan() {
			line := scanner.Text()

			switch {
			case strings.HasPrefix(line, constant.StreamIdentifierPrefix):
				identifier = strings.TrimPrefix(
					line,
					constant.StreamIdentifierPrefix,
				)
			case strings.HasPrefix(line, "event: "):
				name = strings.TrimPrefix(line, "event: ")
				lines = nil
			case strings.HasPrefix(line, constant.StreamPayloadPrefix):
				lines = append(
					lines,
					strings.TrimPrefix(line, constant.StreamPayloadPrefix),
				)
			case line == "" && name != "":
				events <- Event{
					Name:       name,
					Identifier: identifier,
					Payload:    join.NewLine(lines),
				}
				name = ""
				identifier = ""
				lines = nil
			}
		}

		close(events)
	}()

	return events, func() { errors.PanicClose(response.Body) }
}
