package dependency_filter

func (f *Filter) Host(v string) *Filter {
	f.selection.Host = &v

	return f
}
