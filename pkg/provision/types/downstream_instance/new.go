package downstream_instance

func New(
	name string,
	host string,
) *Instance {
	return &Instance{Name: name, Host: host}
}
