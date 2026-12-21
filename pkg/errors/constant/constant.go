package constant

import consoleConstant "github.com/funtimecoding/soil/pkg/console/constant"

const (
	Base = "/api/0"

	UndefinedEnvironment = "undefined"
	UndefinedVersion     = "undefined"
	ReleaseFormat        = "%s@%s"

	HostEnvironment         = "SENTRY_HOST"
	TokenEnvironment        = "SENTRY_TOKEN"
	OrganizationEnvironment = "SENTRY_ORGANIZATION"
	ProjectEnvironment      = "SENTRY_PROJECT"
	LocatorEnvironment      = "SENTRY_LOCATOR"
	PrintEnvironment        = "SENTRY_PRINT"

	ErrorType = "error"

	Response        = "response"
	Body            = "body"
	Process         = "process"
	Command         = "command"
	Output          = "output"
	Stderr          = "stderr"
	Job             = "job"
	Identifier      = "identifier"
	Kind            = "kind"
	Event           = "event"
	Type            = "type"
	Raw             = "raw"
	Upstream        = "upstream"
	Status          = "status"
	Detail          = "detail"
	PeriodEmpty     = ""
	PeriodDay       = "24h"
	PeriodFortnight = "14d"

	SortNewestFirst = "-timestamp"

	UnresolvedFilter = "is:unresolved"
)

var (
	EventFields = []string{
		"id",
		"title",
		"message",
		"project",
		"timestamp",
		"culprit",
	}

	Periods = []string{PeriodEmpty, PeriodDay, PeriodFortnight}
)

var (
	Format = consoleConstant.ColorFormat.Copy()
)

const (
	IssueQueryUnset          = "an issue query names no criterion"
	IssueOrganizationMissing = "an issue query names no organization"
)
