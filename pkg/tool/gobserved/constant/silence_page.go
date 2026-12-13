package constant

import "time"

const (
	AlertPath              = "/alert"
	SilencePath            = "/silence"
	ExpireSuffix           = "/expire"
	FingerprintParameter   = "fingerprint"
	IdentifierParameter    = "identifier"
	SpanField              = "span"
	OverviewSilenceComment = "from the overview"
	SilencesEvent          = "active-silences"
	StaleSilence           = "stale"
	Week                   = 7 * 24 * time.Hour
)

var (
	SilenceSpans = []time.Duration{time.Hour, 24 * time.Hour, Week}
	NarrowLabels = []string{"instance", "namespace", "job", "node", "service"}
)

const (
	AlertDetailEvent = "alert-detail"
	NoLongerFiring   = "No longer firing."
	BackToAlerts     = "Back to the alerts"
	RuleUnread       = "not found among the rules read"
)
