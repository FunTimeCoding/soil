package metric

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/directory"
)

func (s *Service) CachedDirectory(
	x context.Context,
	instance string,
) (*directory.Directory, error) {
	return s.directories.Get(
		instance,
		func() (*directory.Directory, error) {
			return s.Directory(x, instance)
		},
	)
}
