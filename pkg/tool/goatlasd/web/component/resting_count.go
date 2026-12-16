package component

import "github.com/funtimecoding/soil/pkg/tool/goatlasd/model/dependency"

func RestingCount(v []*dependency.Dependency) int {
	var result int

	for _, d := range v {
		if d.Resting {
			result++
		}
	}

	return result
}
