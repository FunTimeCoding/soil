package summary_option

import "time"

type Option struct {
	Start     string
	End       string
	Span      time.Duration
	Dimension string
	Tool      string
	Actor     string
}
