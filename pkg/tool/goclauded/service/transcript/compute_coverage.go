package transcript

import (
	"github.com/funtimecoding/soil/pkg/generative/anthropic/claude/tool_call"
	"github.com/funtimecoding/soil/pkg/system"
	goauditConstant "github.com/funtimecoding/soil/pkg/tool/goaudit/constant"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/scan"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/scan/audit_configuration"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/domain/tool_coverage"
	"github.com/funtimecoding/soil/pkg/vfs/warm_tree"
	"path/filepath"
	"time"
)

func (s *Service) computeCoverage() []*tool_coverage.Server {
	root := s.coverageRoot
	var configurationPaths []string

	for _, p := range goauditConstant.ConfigurationPaths {
		configurationPaths = append(configurationPaths, filepath.Join(root, p))
	}

	configuration := audit_configuration.Load(
		system.FirstFile(configurationPaths...),
	)
	registered := map[string][]string{}

	for server, path := range configuration.ModelContext {
		resolved := filepath.Join(root, path)

		if !system.DirectoryExists(resolved) {
			continue
		}

		names, _ := scan.RegisteredTools(
			scan.Tree(warm_tree.New(resolved)),
			path,
		)
		registered[server] = names
	}

	var calls []*tool_call.Call

	for _, e := range s.Sessions() {
		calls = append(calls, s.ToolCalls(e.Identifier)...)
	}

	return tool_coverage.Compute(
		calls,
		registered,
		configuration.ModelContext,
		configuredServers(root),
		configuration.Aliases,
		time.Now(),
	)
}
