package base

import (
	"github.com/funtimecoding/soil/pkg/directory/face"
	"github.com/funtimecoding/soil/pkg/tool/godirectoryd/option"
)

func (s *Server) daemonOption() *option.Directory {
	result := option.New()
	result.Host = "directory.test"
	result.Source = func() face.DirectoryClient { return s.Source }

	return result
}
