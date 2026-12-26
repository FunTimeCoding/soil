package gateway_route

func (r *Route) AddParent(
	namespace string,
	gateway string,
	listener string,
) *Route {
	r.Parents = append(
		r.Parents,
		&Parent{Namespace: namespace, Gateway: gateway, Listener: listener},
	)

	return r
}
