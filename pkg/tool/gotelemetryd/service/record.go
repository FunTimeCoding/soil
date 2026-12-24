package service

import (
	"context"
	"encoding/json"
	"github.com/funtimecoding/soil/pkg/telemetry/record"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/model/usage_event"
)

func (s *Service) Record(
	x context.Context,
	e *record.Record,
) {
	u := usage_event.Stub()
	u.Tool = e.Tool
	u.Surface = e.Surface
	u.Actor = e.Actor
	u.Outcome = e.Outcome
	u.Kind = e.Kind

	if len(e.Detail) > 0 {
		encoded, marshalError := json.Marshal(e.Detail)

		if marshalError == nil {
			u.Detail = new(string(encoded))
		}
	}

	if f := s.store.Create(context.WithoutCancel(x), u); f != nil {
		s.reporter.CaptureException(f)
	}
}
