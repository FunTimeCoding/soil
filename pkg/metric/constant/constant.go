package constant

const (
	PortEnvironment   = "METRIC_PORT"
	PortUsage         = "Metric listen port"
	OptionalPortUsage = "Metric listen port, no metrics served when 0"
	BindEnvironment   = "METRIC_BIND_ADDRESS"
	BindUsage         = "Metric listen address, every interface when empty"

	Port = 9090

	UpstreamMetric = "upstream_request_duration_seconds"
	UpstreamHelp   = "Calls to upstream hosts by response code, or failure kind when no response arrived"
	IdentityLabel  = "identity"

	TrafficRequestMetric = "served_request_duration_seconds"
	TrafficRequestHelp   = "Requests served by route pattern and response code, streams left out"
	TrafficOpenedMetric  = "served_streams_opened_total"
	TrafficOpenedHelp    = "Event streams and WebSockets opened by route pattern"
	TrafficOpenMetric    = "served_streams_open"
	TrafficOpenHelp      = "Event streams and WebSockets open now by route pattern"
	RouteLabel           = "route"
	UnmatchedRoute       = "unmatched"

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

	PeerCallMetric  = "peer_call_duration_seconds"
	PeerCallHelp    = "Calls a peer's guard let through, by how long the call took"
	ClockTickMetric = "clock_tick_duration_seconds"
	ClockTickHelp   = "Ticks of a named operation clock, by how long the tick took"
	ClockLabel      = "clock"
)
