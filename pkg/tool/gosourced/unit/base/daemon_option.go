package base

import (
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/face"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/option"
)

func (s *Server) daemonOption() *option.Source {
	result := option.New()
	result.Inventory = s.inventory
	result.IndexDirectory = s.indexDirectory
	result.Memory = func() face.Client { return s.Memory }

	return result
}
