package constant

import (
	"github.com/funtimecoding/soil/pkg/identity"
	"regexp"
)

var Identity = identity.New(
	"goaudit",
	"Compliance matrix for services and clients",
	"goaudit [flags] [root...]",
)

var (
	ConfigurationPaths   = []string{".goaudit.yaml", "strata/tool/goaudit.yaml"}
	VersionedPathPattern = regexp.MustCompile(`^/api/v[0-9]+(/|$)`)
	ClaudeSettingsPaths  = []string{
		ClaudeSharedSettingsPath,
		ClaudeLocalSettingsPath,
	}
)

const (
	ClaudeSharedSettingsPath = ".claude/settings.json"
	ClaudeLocalSettingsPath  = ".claude/settings.local.json"
	ConstantDirectory     = "constant"
	ConstantFileName      = "constant.go"
	DetailErrorImport     = "github.com/funtimecoding/soil/pkg/web/detail_error"
	GuardTestFile         = "guard_test.go"
	IgnoredPrefix         = "_"
	IntegrationDirectory  = "integration"
	ModelContextDirectory = "model_context"
	PackageDirectory      = "pkg"
	TestdataDirectory     = "testdata"
	ToolDirectory         = "tool"
	UnitDirectory         = "unit"
)
