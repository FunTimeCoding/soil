package certificate_filter

func (f *Filter) Revoked(v bool) *Filter {
	f.selection.Revoked = &v

	return f
}
