package result

func NewResolution(
	name string,
	kind string,
	server string,
) *Resolution {
	return &Resolution{
		Name:    name,
		Kind:    kind,
		Server:  server,
		Records: []string{},
	}
}
