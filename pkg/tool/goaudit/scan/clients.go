package scan

import (
	"github.com/funtimecoding/soil/pkg/tool/goaudit/constant"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/scan/audit_configuration"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/scan/matrix"
	"io/fs"
	"sort"
)

func Clients(
	v fs.FS,
	repository string,
	configuration *audit_configuration.Configuration,
) []*matrix.Client {
	result := findClients(
		v,
		constant.PackageDirectory,
		constant.PackageDirectory,
		repository,
		configuration,
	)
	sort.Slice(
		result,
		func(
			i int,
			j int,
		) bool {
			if result[i].Repo != result[j].Repo {
				return result[i].Repo < result[j].Repo
			}

			return result[i].Path < result[j].Path
		},
	)

	return result
}
