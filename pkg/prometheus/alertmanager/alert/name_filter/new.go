package name_filter

func New(defaultKeep bool) *Filter {
	return &Filter{KeepUnlisted: defaultKeep}
}
