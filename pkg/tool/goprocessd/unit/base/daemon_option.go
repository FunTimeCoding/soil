package base

import (
	"github.com/funtimecoding/soil/pkg/system/system_tester"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/option"
	"path/filepath"
)

func (s *Server) daemonOption() *option.Option {
	directory := s.t.TempDir()
	system_tester.New(s.t).Write(directory, "Procfile", s.procfile)
	result := option.New()
	result.ProcfilePath = filepath.Join(directory, "Procfile")
	result.EnvrcPath = filepath.Join(directory, ".envrc")

	return result
}
