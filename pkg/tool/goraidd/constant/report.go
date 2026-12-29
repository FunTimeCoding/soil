package constant

import "time"

const (
	ReportClock    = "raid_report"
	ReportInterval = 5 * time.Minute

	ReportSuffix  = "/report"
	ReportElement = "raid-report"
	ReportRefresh = "every 5s"
)

const ReportCandidate = `report_request_time IS NOT NULL OR
	(automatic AND NOT running AND report = '' AND report_failure = '')`
