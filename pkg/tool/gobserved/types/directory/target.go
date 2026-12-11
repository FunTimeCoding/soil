package directory

import "github.com/funtimecoding/soil/pkg/tool/gobserved/types/target"

func (d *Directory) Target(
	job string,
	namespace string,
) *target.Target {
	for _, t := range d.Targets {
		if t.Job == job && t.Namespace == namespace {
			return t
		}
	}

	return nil
}
