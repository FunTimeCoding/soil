package entry_filter

import "time"

func (f *Filter) Start(t time.Time) *Filter {
	f.window().WithStart(t)

	return f
}
