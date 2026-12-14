package strip

import "github.com/funtimecoding/soil/pkg/web/component/strip/span"

func (s *Strip) WithSpans(v ...*span.Span) *Strip {
	s.spans = append(s.spans, v...)

	return s
}
