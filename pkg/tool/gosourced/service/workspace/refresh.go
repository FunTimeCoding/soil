package workspace

import "github.com/funtimecoding/soil/pkg/tool/gosourced/service/workspace/view"

func (s *Service) Refresh() *view.View {
	s.trees.Refresh()

	return view.New(s.workspaces, s.full)
}
