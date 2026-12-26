package change_sink

import (
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/sink_operation"
)

func (s *Sink) Relocate(
	path string,
	target string,
) {
	if !system.Encloses(s.root, path) ||
		!system.Encloses(s.root, target) {
		return
	}

	o := sink_operation.New(constant.OperationRename, path)
	o.Target = target
	s.renames = append(s.renames, o)
}
