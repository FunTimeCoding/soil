package entry_filter

func (f *Filter) Actor(v string) *Filter {
	f.selection.Actor = &v

	return f
}
