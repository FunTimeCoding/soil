package constant

import (
	consoleConstant "github.com/funtimecoding/soil/pkg/console/constant"
	"github.com/prometheus/common/model"
	"time"
)

const Graph = "/graph"
const Graph0Expression = "g0.expr"
const ParseQueryPath = "/api/v1/parse_query"
const (
	VectorSelector = "vectorSelector"
	MatrixSelector = "matrixSelector"
	NodeTypeKey    = "type"
	NodeNameKey    = "name"
)
const (
	MatchEqual    = "="
	MatchNotEqual = "!="
	MatchRegex    = "=~"
	MatchNotRegex = "!~"
)
const (
	HostEnvironment     = "PROMETHEUS_HOST"
	PortEnvironment     = "PROMETHEUS_PORT"
	UserEnvironment     = "PROMETHEUS_USER"
	PasswordEnvironment = "PROMETHEUS_PASSWORD"
	InsecureEnvironment = "PROMETHEUS_INSECURE"
)

const (
	TargetHealth = "up"
	Restart      = "kube_pod_container_status_restarts_total"
	Load1        = "node_load1"
	Load5        = "node_load5"
	Load15       = "node_load15"
)

const (
	Matrix = "matrix"
	Vector = "vector"
	Scalar = "scalar"
	String = "string"
)

const (
	Name          = model.MetricNameLabel
	InstanceLabel = model.InstanceLabel
	TargetLabel   = "target"
	JobLabel      = model.JobLabel

	ContainerLabel   = "container"
	DaemonSetLabel   = "daemonset"
	DeploymentLabel  = "deployment"
	EndpointLabel    = "endpoint"
	NamespaceLabel   = "namespace"
	NodeLabel        = "node"
	PodLabel         = "pod"
	ScopeLabel       = "scope"
	ServiceLabel     = "service"
	StateLabel       = "state"
	StatefulSetLabel = "statefulset"
)

var Format = consoleConstant.ColorFormat.Copy().Tag(
	consoleConstant.TagCategory,
	consoleConstant.TagEmoji,
	consoleConstant.TagInstance,
)

const (
	None        = "none"
	NoComment   = "no comment"
	UnknownRule = "unknown rule"

	AlertmanagerDefaultDuration = 10 * time.Minute

	AlertmanagerHostEnvironment     = "ALERTMANAGER_HOST"
	AlertmanagerPortEnvironment     = "ALERTMANAGER_PORT"
	AlertmanagerUserEnvironment     = "ALERTMANAGER_USER"
	AlertmanagerPasswordEnvironment = "ALERTMANAGER_PASSWORD"
	AlertmanagerInsecureEnvironment = "ALERTMANAGER_INSECURE"

	AmtoolCommand = "amtool"

	AmtoolPath          = "amtool"
	AmtoolConfiguration = "config.yml"

	AmtoolConfigurationPrefix = "config-"

	KubernetesPrefix = "Kube"

	HighMemoryUsage = "HighMemoryUsage"

	Alerts = "/alerts"

	PermanentTag = "#permanent"
)

const (
	AlertnameLabel  = model.AlertNameLabel
	AlertStateLabel = "alertstate"
	AlertsMetric    = "ALERTS"

	SummaryLabel     = "summary"
	DescriptionLabel = "description"
	PrometheusLabel  = "prometheus"
	SeverityLabel    = "severity"
	MessageLabel     = "message"
)

const (
	ActiveState     = "active"
	SuppressedState = "suppressed"
)

const (
	CriticalSeverity    = "critical"
	InformationSeverity = "info"
	NoneSeverity        = "none"
	UnknownSeverity     = "unknown"
	WarningSeverity     = "warning"
)

const ExpiredState = "expired"
const NodeNotReady = "KubeNodeNotReady"

var (
	AlertmanagerFormat = consoleConstant.ColorFormat.Copy().Tag(
		consoleConstant.TagComment,
	)

	AlertStates = []string{ActiveState, SuppressedState}
	Severities  = []string{
		CriticalSeverity,
		WarningSeverity,
		InformationSeverity,
		NoneSeverity,
		UnknownSeverity,
	}
	SevereSeverities = []string{CriticalSeverity, WarningSeverity}
	RedSeverities    = []string{CriticalSeverity}
	YellowSeverities = []string{WarningSeverity}
)

const (
	Silent = "silent"

	NoHost = "no host"
)

const PushgatewayPort = int(9091)

var ExampleGroups = []string{
	"alertmanager",
	"events",
	"go",
	"kube",
	"net",
	"node",
	"pg",
	"postgres",
	"probe",
	"process",
	"prometheus",
	"promhttp",
	"pushgateway",
	"reloader",
}

const (
	HistoryNameColumn  = "name"
	HistoryRetention   = 30 * 24 * time.Hour
	HistoryRecentSpan  = time.Hour
	HistoryTopSpan     = 7 * 24 * time.Hour
	HistoryTopDefault  = 25
	HistoryPageDefault = 5
	HistoryPageMaximum = 25
)

const HistoryQueryUnset = "a history query names no criterion"
