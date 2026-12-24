package constant

const (
	PortEnvironment = "METRIC_PORT"
	PortUsage       = "Metric listen port"
	BindEnvironment = "METRIC_BIND_ADDRESS"
	BindUsage       = "Metric listen address, every interface when empty"

	Port = 9090

	UpstreamMetric = "upstream_request_duration_seconds"
	UpstreamHelp   = "Calls to upstream hosts by response code, or failure kind when no response arrived"
	IdentityLabel  = "identity"

	PeerReachableMetric = "peer_reachable"
	PeerReachableHelp   = "Whether a guarded peer answers: 0 while it is in an outage"
	PeerCallsMetric     = "peer_calls_total"
	PeerCallsHelp       = "Calls through a peer's guard by the class of what the caller got back"
	PeerHostMetric      = "peer_host"
	PeerHostHelp        = "Where a guarded peer is dialed: the host of its address"
	PeerDetachedMetric  = "peer_detached"
	PeerDetachedHelp    = "Whether a peer's device is unplugged: 1 while the caller's own side lacks it, which is no outage"
	PeerLabel           = "peer"
	ClassLabel          = "class"
	HostLabel           = "host"
)
