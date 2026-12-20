package instance

func New(
	name string,
	path string,
) *Instance {
	return &Instance{Name: name, Path: path}
}
