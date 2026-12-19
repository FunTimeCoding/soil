package entry_filter

func (f *Filter) Service(v string) *Filter {
	f.selection.Service = &v

	return f
}
