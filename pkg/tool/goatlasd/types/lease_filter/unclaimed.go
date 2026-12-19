package lease_filter

func (f *Filter) Unclaimed() *Filter {
	f.selection.Unclaimed = true

	return f
}
