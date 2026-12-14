package span

import "time"

func New(
	start time.Time,
	end time.Time,
	title string,
) *Span {
	return &Span{Start: start, End: end, Title: title}
}
