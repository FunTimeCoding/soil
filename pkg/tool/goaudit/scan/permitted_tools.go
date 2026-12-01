package scan

import (
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/constant"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/scan/claude_settings"
	"strings"
)

func permittedTools(base string) (map[string][]string, map[string]string) {
	servers := make(map[string][]string)
	source := make(map[string]string)

	for _, path := range constant.ClaudeSettingsPaths {
		b, e := system.ReadBytes(base, path)

		if e != nil {
			continue
		}

		var s claude_settings.Settings

		if f := notation.DecodeBytes(b, &s); f != nil {
			continue
		}

		for _, entry := range permissionEntries(&s) {
			server, tool, found := strings.Cut(
				strings.TrimPrefix(
					entry,
					generativeConstant.ModelContextToolPrefix,
				),
				generativeConstant.ModelContextToolSeparator,
			)

			if !found {
				continue
			}

			servers[server] = append(servers[server], tool)
			source[entry] = path
		}
	}

	return servers, source
}
