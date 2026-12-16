package dependency_tester

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/dependency"
)

func (s *Source) Dependencies(
	context.Context,
) ([]*dependency.Dependency, error) {
	var result []*dependency.Dependency

	for _, d := range s.List {
		copied := *d
		result = append(result, &copied)
	}

	return result, nil
}
