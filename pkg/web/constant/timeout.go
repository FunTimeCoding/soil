package constant

import "time"

const (
	DialTimeout               = 10 * time.Second
	ProbeDialTimeout          = 3 * time.Second
	HandshakeTimeout          = 10 * time.Second
	ResponseHeaderTimeout     = 30 * time.Second
	LongResponseHeaderTimeout = 30 * time.Minute
	IdleTimeout               = 90 * time.Second
	SendPingTimeout           = 30 * time.Second
	PingTimeout               = 15 * time.Second
	KeepAlive                 = 30 * time.Second
	RequestHeaderTimeout      = 10 * time.Second
	PushTimeout               = 10 * time.Second
	ShutdownTimeout           = 5 * time.Second
	ShutdownTestTimeout       = 2 * time.Second
	CancelTestWait            = 100 * time.Millisecond
	MaximumIdle               = 100
)
