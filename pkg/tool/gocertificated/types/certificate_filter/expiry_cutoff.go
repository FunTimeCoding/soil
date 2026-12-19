package certificate_filter

import "time"

func (f *Filter) ExpiryCutoff(t time.Time) *Filter {
	f.selection.ExpiryCutoff = &t

	return f
}
