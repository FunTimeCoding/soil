package base

import (
	"github.com/funtimecoding/soil/pkg/gitlab/face"
	goclauded "github.com/funtimecoding/soil/pkg/tool/goclauded/face"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/option"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/types/gitlab_instance"
)

func (s *Server) daemonOption() *option.Gitlab {
	result := option.New()
	result.Inventory = s.Inventory()
	result.Client = func(i *gitlab_instance.Instance) (face.GitLabClient, error) {
		return s.Instance(i.Name), nil
	}
	result.LitePath = s.Path
	result.MergeLabel = s.MergeLabel

	if c := s.Connector(); c != nil {
		result.Connector = func() goclauded.Client { return c }
	}

	return result
}
