package base

import (
	"github.com/funtimecoding/soil/pkg/gitlab/face"
	goclauded "github.com/funtimecoding/soil/pkg/tool/goclauded/face"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/inventory/instance"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/option"
)

func (s *Server) daemonOption() *option.Gitlab {
	result := option.New()
	result.Inventory = s.Inventory()
	result.Client = func(i *instance.Instance) (face.GitLabClient, error) {
		return s.Instance(i.Name), nil
	}
	result.LitePath = s.Path

	if c := s.Connector(); c != nil {
		result.Connector = func() goclauded.Client { return c }
	}

	return result
}
