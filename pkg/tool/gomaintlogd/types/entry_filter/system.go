package entry_filter

func (f *Filter) System(v string) *Filter {
	f.selection.System = &v

	return f
}
