package workspace

import (
	"github.com/funtimecoding/soil/pkg/lint/analyzer/unclosed_resource"
	"github.com/funtimecoding/soil/pkg/lint/face"
	"github.com/funtimecoding/soil/pkg/source/index/cache"
	"github.com/funtimecoding/soil/pkg/vfs/warm_forest"
)

func New(indexDirectory string) *Service {
	trees := warm_forest.New()

	return &Service{
		trees: trees,
		workspaces: cache.New(
			indexDirectory,
			trees,
			face.Kind(),
			unclosed_resource.Kind(),
		),
		indexDirectory: indexDirectory,
	}
}
