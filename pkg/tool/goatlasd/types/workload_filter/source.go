package workload_filter

func (f *Filter) Source(v string) *Filter {
	f.selection.Source = &v

	return f
}
