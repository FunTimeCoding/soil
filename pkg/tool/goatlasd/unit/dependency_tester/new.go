package dependency_tester

import "github.com/funtimecoding/soil/pkg/tool/goatlasd/model/dependency"

func New(list ...*dependency.Dependency) *Source {
	return &Source{List: list}
}
