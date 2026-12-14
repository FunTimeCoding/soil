package constant

import "time"

const (
	ChartLead        = time.Hour
	ChartReach       = 24 * time.Hour
	ChartPoints      = 120
	ChartStepMinimum = 30 * time.Second
	ChartAlertKind   = "alert chart"
)

const (
	ChartSuffix         = "/chart"
	ChartRefresh        = "load, every 60s"
	ChartValueLabel     = "measured"
	ChartThresholdClass = "chart-threshold"
	ChartThresholdLabel = "threshold"
	ChartRangeHeadroom  = 1.1
	ChartMissingSeries  = "Fires on a missing series, so there is nothing to chart."
	ChartWindowEmpty    = "No data for this alert in the window."
	ChartUnreachable    = "Prometheus did not answer, so the chart is left out."
)

var ChartSeriesClasses = []string{"chart-series-a", "chart-series-b"}
