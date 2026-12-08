package repository

import (
	"github.com/funtimecoding/soil/pkg/vfs/warm_forest"
	"io/fs"
)

func New(
	root string,
	files fs.FS,
) *Repository {
	return NewWithForest(root, files, warm_forest.New())
}
