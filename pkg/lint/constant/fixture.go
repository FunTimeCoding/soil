package constant

import "github.com/funtimecoding/soil/pkg/lint/types/restriction"

const (
	FixtureRootName          = "alfa"
	FixtureModuleName        = "alfa"
	FixtureInterfaceName     = "alfa"
	FixtureCommandName       = "alfa"
	FixtureToolUseIdentifier = "alfa"
)

const FixtureInspectionRepository = "repository"

var FixtureRestrictions = []restriction.Restriction{
	{
		Package:         "example/fakegorm",
		Symbol:          "Open",
		AllowedPackages: []string{"example/blessed"},
		Message:         "open through the blessed package",
	},
	{
		Package:         "example/fakegorm",
		Symbol:          "Shared",
		AllowedPackages: []string{"example/blessed"},
		Message:         "share through the blessed package",
	},
	{
		Package:         "example/fakegorm",
		Receiver:        "DB",
		Symbol:          "Begin",
		AllowedPackages: []string{"example/blessed"},
		Message:         "begin through the blessed package",
	},
}

var FixtureUnderlyingRestrictions = []restriction.Restriction{
	{
		Package:         "example/fakehttp",
		Symbol:          "Body",
		AllowedPackages: []string{"example/blessed"},
		Message:         "build bodies in the blessed package",
		Underlying:      true,
	},
}

var FixtureLiteralRestrictions = []restriction.Restriction{
	{
		Package:         "example/fakehttp",
		Symbol:          "Client",
		AllowedPackages: []string{"example/blessed"},
		Message:         "build clients in the blessed package",
	},
}
