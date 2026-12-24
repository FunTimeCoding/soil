package environment

import "github.com/funtimecoding/soil/pkg/integers64"

func SliceInteger64(name string) []int64 {
	return integers64.MustParseAll(Slice(name))
}
