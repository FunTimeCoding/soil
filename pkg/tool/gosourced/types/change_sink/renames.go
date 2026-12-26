package change_sink

import "github.com/funtimecoding/soil/pkg/tool/gosourced/types/sink_operation"

func (s *Sink) Renames() []*sink_operation.Operation {
	return s.renames
}
