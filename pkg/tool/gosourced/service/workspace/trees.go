package workspace

import "github.com/funtimecoding/soil/pkg/vfs/warm_forest"

func (s *Service) Trees() *warm_forest.Forest {
	return s.trees
}
