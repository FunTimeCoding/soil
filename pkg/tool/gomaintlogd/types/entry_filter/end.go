package entry_filter

import "time"

func (f *Filter) End(t time.Time) *Filter {
	f.window().WithEnd(t)

	return f
}
