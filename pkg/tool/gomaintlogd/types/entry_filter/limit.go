package entry_filter

func (f *Filter) Limit(v int) *Filter {
	f.selection.Limit = &v

	return f
}
