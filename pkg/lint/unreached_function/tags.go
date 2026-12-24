package unreached_function

import (
	"github.com/funtimecoding/soil/pkg/source/build_tag"
	"os"
	"slices"
)

func tags(directories []string) []string {
	var result []string

	for _, d := range directories {
		result = append(result, build_tag.Discover(os.DirFS(d))...)
	}

	slices.Sort(result)

	return slices.Compact(result)
}
