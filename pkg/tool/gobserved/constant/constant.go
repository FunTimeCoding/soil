package constant

import (
	grafanaConstant "github.com/funtimecoding/soil/pkg/grafana/constant"
	"github.com/funtimecoding/soil/pkg/identity"
	"github.com/funtimecoding/soil/pkg/identity/paragraph"
	inventoryConstant "github.com/funtimecoding/soil/pkg/inventory/constant"
	"regexp"
	"time"
)

var IdentifierPattern = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,40}$`)
var Identity = identity.New(
	"gobserved",
	"Prometheus, Alertmanager and Grafana: queries, alerts, and dashboards written from files",
	"gobserved [flags]",
).WithInstructions(
	"Prometheus queries and rules, Alertmanager alerts and silences, and Grafana dashboards kept as files in git.",
	paragraph.New(
		inventoryConstant.MultiInstance,
		inventoryConstant.MultiInstanceInstruction,
	),
)

const (
	FileExtension = ".yaml"
	PeerName      = "grafana"
	ApplyInterval = time.Minute
	DashboardTag  = "gobserved"
)

var SourceTypes = []string{
	grafanaConstant.PrometheusType,
	grafanaConstant.LokiType,
}

const (
	HostEnvironment     = "GOBSERVE_HOST"
	PortEnvironment     = "GOBSERVE_PORT"
	InsecureEnvironment = "GOBSERVE_INSECURE"
	TokenEnvironment    = "GOBSERVE_TOKEN"
)

const (
	ListDashboards      = "list_dashboards"
	GetDashboard        = "get_dashboard"
	GetDashboardQueries = "get_dashboard_queries"
	GetDashboardExport  = "get_dashboard_export"
)

var DashboardTools = []string{
	ListDashboards,
	GetDashboard,
	GetDashboardQueries,
	GetDashboardExport,
}

const (
	IdentifierAttribute = "identifier"
	TitleAttribute      = "title"
)

const (
	FixturePrometheus     = "prometheus-alfa"
	FixtureLoki           = "loki-alfa"
	FixtureModelExtension = ".json"
	FixtureAddress        = "grafana.test:3000"
	FixtureProbe          = 10 * time.Millisecond
	FixtureInstance       = "november"
	FixtureFolder         = "Mike"
)

const (
	StatKind   = "stat"
	TableKind  = "table"
	LogsKind   = "logs"
	SeriesKind = "series"
)

const (
	QuarterWidth = "quarter"
	ThirdWidth   = "third"
	HalfWidth    = "half"
	FullWidth    = "full"
)

var Widths = map[string]int{
	QuarterWidth: 6,
	ThirdWidth:   8,
	HalfWidth:    12,
	FullWidth:    24,
}

const (
	StatWidth    = 6
	StatHeight   = 4
	TableHeight  = 8
	LogsHeight   = 24
	SeriesHeight = 8
)

const (
	Refresh       = "30s"
	Timezone      = "browser"
	SchemaVersion = 38
	BaseColor     = "green"
	Reference     = "A"
)

var (
	DashboardOperations = []string{
		"GetDashboards",
		"GetDashboard",
		"GetDashboardQueries",
		"GetDashboardExport",
	}
	AlertOperations = []string{
		"GetAlerts",
		"GetSilences",
		"PostSilence",
		"DeleteSilence",
	}
	RuleOperations    = []string{"GetRules"}
	LogOperations     = []string{"GetLogs", "GetLogMetric"}
	HistoryOperations = []string{
		"GetHistory",
		"GetHistoryAfter",
		"GetHistoryByIdentifier",
		"GetHistoryRecent",
		"GetHistoryTop",
		"GetHistoryStatus",
	}
)

const FixtureSilenceBody = `{"alert":"Watchdog"}`
