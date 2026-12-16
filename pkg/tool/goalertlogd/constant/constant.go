package constant

import (
	"github.com/funtimecoding/soil/pkg/identity"
	prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"
	"time"
)

var Identity = identity.New(
	"goalertlogd",
	"Alert lifecycle tracker",
	"goalertlogd",
).WithInstructions(
	"Alert lifecycle tracker - query active, recent, and top alerts. Tracks when alerts start, end, and recur.",
)

const (
	PollInterval = time.Minute
	Retention    = 30 * 24 * time.Hour
)

const (
	AlertmanagerPeer = "alertmanager upstream"
)

const (
	GetAlerts       = "get_alerts"
	GetRecentAlerts = "get_recent_alerts"
	GetTopAlerts    = "get_top_alerts"
	GetStatus       = "get_status"

	End   = "end"
	N     = "n"
	Start = "start"

	DashboardTitle = "Dashboard"
	DashboardPath  = "/"
	RecentTitle    = "Recent"
	RecentPath     = "/recent"

	PageDefault = prometheusConstant.HistoryPageDefault
	PageMaximum = prometheusConstant.HistoryPageMaximum

	AlertSelector = "select the alerts by exactly one of name, after or identifier"

	DateFormat = "2006-01-02T15:04:05Z07:00"
	Firing     = "firing"
	Resolved   = "resolved"

	HostEnvironment     = "GOALERTLOG_HOST"
	PortEnvironment     = "GOALERTLOG_PORT"
	InsecureEnvironment = "GOALERTLOG_INSECURE"
	TokenEnvironment    = "GOALERTLOG_TOKEN" // #nosec G101

	EventSummary = "summary"
	EventTop     = "top"
	TopMark      = "top-table"
	RecentMark   = "recent-table"

	AlertsPath    = "/alerts"
	AlertFeedPath = "/api/alerts"
	NameParameter = "name"
	FilterFormat  = "2006-01-02T15:04"
)
