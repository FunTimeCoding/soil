package gateway_listener

func New(
	namespace string,
	gateway string,
	name string,
	host string,
	port int,
) *Listener {
	return &Listener{
		Namespace: namespace,
		Gateway:   gateway,
		Name:      name,
		Host:      host,
		Port:      port,
	}
}
