package convert

import (
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/model/installed_package"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/model/system"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/types/policy_version"
)

func Snapshot(
	name string,
	v *server.SystemSnapshot,
) (*system.System, []installed_package.Package) {
	priority := 0

	if v.Priority != nil {
		priority = *v.Priority
	}

	result := system.New(name, v.Release, priority)

	if v.Kernel != nil {
		result.Kernel = *v.Kernel
	}

	if v.Labels != nil {
		result.Labels = *v.Labels
	}

	result.ListsUpdated = v.ListsUpdated
	result.KernelMetapackageInstalled = v.KernelMetapackageInstalled

	if v.KernelVersions != nil {
		for _, o := range *v.KernelVersions {
			result.KernelVersions = append(
				result.KernelVersions,
				policy_version.New(o.Version, o.Priority, o.Origins),
			)
		}
	}

	packages := make([]installed_package.Package, 0, len(v.Packages))

	for _, p := range v.Packages {
		if p == nil {
			continue
		}

		candidate := ""

		if p.Candidate != nil {
			candidate = *p.Candidate
		}

		packages = append(
			packages,
			*installed_package.New(
				p.Name,
				p.Version,
				p.Source,
				p.SourceVersion,
				candidate,
			),
		)
	}

	return result, packages
}
