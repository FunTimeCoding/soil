package scan

import (
	"fmt"
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/lint/concern"
	"github.com/funtimecoding/soil/pkg/source/warm_tree"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/constant"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/scan/audit_configuration"
	"path/filepath"
	"sort"
)

func ModelContextPermissions(
	base string,
	configuration *audit_configuration.Configuration,
) []*concern.Concern {
	if len(configuration.ModelContext) == 0 {
		return nil
	}

	servers, source := permittedTools(base)
	keys := make([]string, 0, len(servers))

	for server := range servers {
		if _, mapped := configuration.ModelContext[server]; mapped {
			keys = append(keys, server)
		}
	}

	sort.Strings(keys)
	var result []*concern.Concern

	for _, server := range keys {
		path := configuration.ModelContext[server]
		resolved := filepath.Join(base, path)

		if !system.DirectoryExists(resolved) {
			result = append(
				result,
				concern.NewPackage(
					constant.MappedServiceMissingKey,
					constant.MappedServiceMissingText,
					path,
				),
			)

			continue
		}

		names, concerns := RegisteredTools(Tree(warm_tree.New(resolved)), path)
		result = append(result, concerns...)
		registered := make(map[string]bool)

		for _, name := range names {
			registered[name] = true
		}

		for _, tool := range servers[server] {
			if registered[tool] {
				continue
			}

			entry := join.Empty(
				generativeConstant.ModelContextToolPrefix,
				server,
				generativeConstant.ModelContextToolSeparator,
				tool,
			)
			result = append(
				result,
				concern.NewPackage(
					constant.StaleToolPermissionKey,
					fmt.Sprintf("%s not registered by %s", entry, path),
					source[entry],
				),
			)
		}
	}

	return result
}
