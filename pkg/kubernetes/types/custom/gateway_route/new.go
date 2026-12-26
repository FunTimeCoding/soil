package gateway_route

func New(
	namespace string,
	name string,
	hosts ...string,
) *Route {
	return &Route{Namespace: namespace, Name: name, Hosts: hosts}
}
