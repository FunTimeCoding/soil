package constant

import "time"

const (
	ListErrorIssues  = "list_error_issues"
	GetErrorIssue    = "get_error_issue"
	DeleteErrorIssue = "delete_error_issue"

	IssueKind = "error issue"

	FingerprintGroup = "fingerprint"
	MessageGroup     = "message"
	StackGroup       = "stack"

	GroupKeyColumn = "group_key"
	TitleColumn    = "title"
	LevelColumn    = "level"
	ServiceColumn  = "service"
	CountColumn    = "count"
	LastTimeColumn = "last_time"
	ReportColumn   = "report"

	EnvelopePattern = "POST /api/{project}/envelope/{$}"
	EnvelopeSize    = 1 << 20
	EventItem       = "event"
	ReportFailText  = "error_report_fail"
	LogError        = "error"

	ReporterModule = "github.com/funtimecoding/soil/pkg/errors/sentry/reporter"

	ErrorsTitle = "Errors"
	ErrorsPath  = "/errors"
	ErrorPath   = "/error"

	IssueMetric   = "telemetry_error_issues"
	IssueHelp     = "Open error issues, by the service that reported last"
	FailureMetric = "telemetry_error_failures_total"
	FailureHelp   = "Error reports that could not be taken in"
	ServiceLabel  = "service"
	ScrapeWait    = 5 * time.Second
)

var AmbientContexts = []string{"device", "os", "runtime"}
