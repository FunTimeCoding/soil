package process_supervisor

import (
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/external/child_process"
)

func (s *Supervisor) process(name string) (*child_process.Process, error) {
	if p := s.findProcess(name); p != nil {
		return p, nil
	}

	return nil, not_found.New(constant.ProcessKind, name)
}
