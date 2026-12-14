package constant

import "time"

const (
	HistoryReach       = 30 * 24 * time.Hour
	HistoryPoints      = 8640
	HistoryEpisodeCap  = 10
	HistorySuffix      = "/history"
	HistoryRefresh     = "load, every 60s"
	RetentionSeparator = " or "
	HistoryRangeFormat = "max_over_time(%s%s[%s])"
)

const (
	HistoryQuiet       = "The rule did not fire in the window."
	HistoryUnreachable = "Prometheus did not answer, so the history is left out."
	HistoryOwnLabel    = "this alert"
)
