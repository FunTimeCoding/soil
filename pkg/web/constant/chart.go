package constant

import "time"

const (
	ChartViewWidth    = 720.0
	ChartViewHeight   = 260.0
	ChartMarginLeft   = 44.0
	ChartMarginRight  = 56.0
	ChartMarginTop    = 14.0
	ChartMarginBottom = 26.0
)

const ChartTextElement = "text"
const (
	ChartHourSpan    = 48 * time.Hour
	ChartTickMaximum = 8
	ChartHourLayout  = "15:04"
	ChartDayLayout   = "Mon"
)

const ChartGridTarget = 4

var ChartNiceFactors = []float64{1, 2, 2.5, 5, 10}
var ChartHourIntervals = []time.Duration{
	time.Hour,
	2 * time.Hour,
	3 * time.Hour,
	6 * time.Hour,
	12 * time.Hour,
}
