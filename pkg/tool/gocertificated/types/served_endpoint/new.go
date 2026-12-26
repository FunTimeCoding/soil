package served_endpoint

func New(
	target string,
	port int,
) *Endpoint {
	return &Endpoint{Target: target, Port: port}
}
