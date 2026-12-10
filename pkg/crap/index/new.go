package index

import "github.com/funtimecoding/soil/pkg/crap/function"

func New(root string) *Index {
	return &Index{Root: root, functions: map[string]*function.Function{}}
}
