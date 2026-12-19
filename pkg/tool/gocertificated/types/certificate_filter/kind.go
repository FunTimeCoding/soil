package certificate_filter

func (f *Filter) Kind(v string) *Filter {
	f.selection.Kind = &v

	return f
}
