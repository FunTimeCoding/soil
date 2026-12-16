package constant

import "time"

const (
	HistoryPath        = "/history"
	HistoryFeedPath    = "/api/history"
	HistoryRegionPath  = "/history/region"
	WindowParameter    = "window"
	DayWindow          = "day"
	WeekWindow         = "week"
	MonthWindow        = "month"
	HistoryRecordCap   = 100
	HistoryRuleCount   = 25
	HistoryDaySpan     = 24 * time.Hour
	HistoryWeekSpan    = 7 * 24 * time.Hour
	HistoryMonthSpan   = 30 * 24 * time.Hour
	HistoryWindowQuiet = "Nothing fired in the window."
	HistoryRuleQuiet   = "Nothing recorded for this alert in the last 30 days."
	HistoryRulesTitle  = "Most frequent"
	HistoryFiredTitle  = "Fired"
	HistoryBackLabel   = "All alerts"
)

var HistoryWindows = []string{DayWindow, WeekWindow, MonthWindow}
