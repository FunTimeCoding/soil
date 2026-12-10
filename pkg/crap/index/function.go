package index

import "github.com/funtimecoding/soil/pkg/crap/function"

func (i *Index) Function(key string) *function.Function {
	return i.functions[key]
}
