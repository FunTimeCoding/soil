package dependency_tester

import "github.com/funtimecoding/soil/pkg/tool/goatlasd/model/dependency"

type Source struct {
	List []*dependency.Dependency
}
