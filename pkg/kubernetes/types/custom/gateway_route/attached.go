package gateway_route

func (r *Route) Attached(
	namespace string,
	gateway string,
	listener string,
) bool {
	for _, p := range r.Parents {
		if p.Namespace == namespace && p.Gateway == gateway &&
			(p.Listener == "" || p.Listener == listener) {
			return true
		}
	}

	return false
}
