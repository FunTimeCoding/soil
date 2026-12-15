package constant

import "github.com/funtimecoding/soil/pkg/identity"

var Identity = identity.New(
	"gobserve",
	"Observability checks: Alertmanager alerts and silences, Loki logs, Sentry issues, Kubernetes events, Opsgenie alerts",
	"gobserve <command> [flags]",
)

const (
	AlertUsage        = "alert"
	SilenceUsage      = "silence"
	LogCommand        = "log"
	LogUsage          = "log [container]"
	HistoryUsage      = "history"
	SentryUsage       = "sentry"
	IssueUsage        = "issue [short identifier]"
	ReleaseUsage      = "release"
	KubernetesUsage   = "kubernetes"
	EventUsage        = "event"
	OpsgenieUsage     = "opsgenie"
	AlertmanagerUsage = "alertmanager"
	ContextUsage      = "context [name]"
)

const CopyableUsage = "Disable OSC8 links and add a copyable link instead"
const (
	DashboardUsage    = "dashboard"
	InstanceFlag      = "instance"
	InstanceUsage     = "Inventory instance whose Grafana to read; optional where one instance has a Grafana"
	LokiInstanceUsage = "Inventory instance whose Loki to read; optional where one instance has a Loki"
)
