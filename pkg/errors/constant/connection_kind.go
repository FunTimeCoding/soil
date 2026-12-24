package constant

const (
	Unreachable = "unreachable"
	Timeout     = "timeout"
	Dropped     = "dropped"

	Refused          = "connection refused"
	UnknownHost      = "unknown host"
	NoRoute          = "no route to host"
	NetworkOffline   = "network is down"
	Untrusted        = "untrusted certificate"
	DeadlineExceeded = "timed out"
	Broken           = "connection dropped"
	StreamClosed     = "http2: stream closed"
	ConnectionLost   = "http2: client connection lost"
	IdleClosed       = "http: server closed idle connection"
	GoneAway         = "http2: server sent GOAWAY"
)
