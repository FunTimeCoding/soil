package constant

import "time"

const EveryAddress = "0.0.0.0/0"
const (
	PrometheusPeer     = "prometheus"
	DependencyQuery    = "peer_host"
	DependencyInterval = time.Minute
	JobLabel           = "job"
	PeerLabel          = "peer"
	HostLabel          = "host"
	RestingMetric      = "atlas_peer_resting"
	RestingHelp        = "1 while the host a peer is dialed at is asleep or not active in NetBox, so its absence is expected"
)
