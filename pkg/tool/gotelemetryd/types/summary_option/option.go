package summary_option

import "time"

type Option struct {
	Start   string
	End     string
	Span    time.Duration
	GroupBy string
	Tool    string
	Actor   string
}
