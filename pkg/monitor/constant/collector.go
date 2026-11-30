package constant

import (
	"github.com/funtimecoding/soil/pkg/monitor/collector"
	"github.com/funtimecoding/soil/pkg/monitor/helper"
	"github.com/funtimecoding/soil/pkg/monitor/item/source"
	"time"
)

var (
	DefaultWeights = helper.SeverityWeights(3, 2, 1)
	DefaultSource  = source.New(1, 0, 0, 0, 0, DefaultWeights)
)
var MonitorCollector = collector.New(
	"undefined",
	"monitor",
	"undefined",
	0,
	DefaultSource,
)

var (
	GoBrew = collector.New(
		"gobrew",
		"brew",
		"Homebrew packages",
		10*time.Minute,
		DefaultSource,
	)
	GoAlert = collector.New(
		"gobserve alert",
		"alert",
		"Prometheus alerts",
		2*time.Minute,
		DefaultSource,
	)
	GoFile = collector.New(
		"gofile",
		"file",
		"File changes",
		time.Minute,
		DefaultSource,
	)
	GoGenie = collector.New(
		"gobserve opsgenie alert",
		"opsgenie",
		"Opsgenie alerts",
		time.Minute,
		DefaultSource,
	)
	GoGitHubJob = collector.New(
		"goforge github job",
		"ghjob",
		"GitHub jobs",
		5*time.Minute,
		DefaultSource,
	)
	GoGitHubPullRequest = collector.New(
		"goforge github pull-request",
		"ghpr",
		"GitHub pull requests",
		5*time.Minute,
		DefaultSource,
	)
	GoGitLab = collector.New(
		"goforge gitlab job",
		"gitlab",
		"GitLab jobs",
		5*time.Minute,
		DefaultSource,
	)
	GoGitStatus = collector.New(
		"gogitstatus",
		"git",
		"Git repositories",
		10*time.Minute,
		DefaultSource,
	)
	GoJira = collector.New(
		"goatlassian jira list-open-issues",
		"jira",
		"Jira issues",
		5*time.Minute,
		DefaultSource,
	)
	GoKevt = collector.New(
		"gobserve kubernetes event",
		"event",
		"Kubernetes events",
		5*time.Minute,
		DefaultSource,
	)
	GoLicense = collector.New(
		"gomodule license",
		"license",
		"dependency licenses",
		time.Hour,
		DefaultSource,
	)
	GoSentry = collector.New(
		"gobserve sentry issue",
		"sentry",
		"Sentry issues",
		time.Minute,
		DefaultSource,
	)
	GoSilence = collector.New(
		"gobserve silence",
		"silence",
		"silences",
		time.Minute,
		DefaultSource,
	)
	GoStale = collector.New(
		"gomodule stale",
		"stale",
		"stale dependencies",
		time.Hour,
		DefaultSource,
	)
	GoVersion = collector.New(
		"gomodule version",
		"go",
		"Go projects",
		10*time.Minute,
		DefaultSource,
	)
)

var Collectors = []*collector.Collector{
	GoBrew,
	GoAlert,
	GoFile,
	GoGenie,
	GoGitHubJob,
	GoGitHubPullRequest,
	GoGitLab,
	GoGitStatus,
	GoJira,
	GoKevt,
	GoLicense,
	GoSentry,
	GoSilence,
	GoStale,
	GoVersion,
}
