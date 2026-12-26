package change_sink

import (
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/sink_operation"
)

func (s *Sink) Rename(
	path string,
	target string,
) {
	if !s.encloses(path, target) {
		return
	}

	if system.DirectoryExists(path) {
		s.layer.MoveDirectory(path, target)
	} else {
		s.layer.Move(path, target)
	}

	o := sink_operation.New(constant.OperationRename, path)
	o.Target = target
	s.renames = append(s.renames, o)
	s.changes++
}
