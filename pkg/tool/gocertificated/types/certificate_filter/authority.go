package certificate_filter

func (f *Filter) Authority(v string) *Filter {
	f.selection.Authority = &v

	return f
}
