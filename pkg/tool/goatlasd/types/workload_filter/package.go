package workload_filter

func (f *Filter) Package(v string) *Filter {
	f.selection.Package = &v

	return f
}
