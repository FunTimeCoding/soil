package convert

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/dependency"
)

func DependencySlice(v []*dependency.Dependency) []server.Dependency {
	result := []server.Dependency{}

	for _, e := range v {
		result = append(result, *Dependency(e))
	}

	return result
}
