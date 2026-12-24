package outage_edge

func Start(
	host string,
	reason string,
) *Edge {
	return &Edge{Host: host, Unreachable: true, Reason: reason}
}
