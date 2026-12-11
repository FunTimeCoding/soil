package constant

import (
	"github.com/funtimecoding/soil/pkg/network"
	"time"
)

const LocalhostAddressString = "127.0.0.1"
const NullPhysicalAddressString = "00:00:00:00:00:00"

var NullPhysicalAddress = network.PhysicalAddress(NullPhysicalAddressString)

const (
	KindAddress     = "A"
	KindAddressSix  = "AAAA"
	KindCanonical   = "CNAME"
	KindText        = "TXT"
	KindMail        = "MX"
	KindNameServer  = "NS"
	KindService     = "SRV"
	KindPointer     = "PTR"
	SystemResolver  = "system"
	DomainPort      = "53"
	DiscardPort     = "9"
	DatagramNetwork = "udp"
	StreamNetwork   = "tcp"
	AnyNetwork      = "ip"
)

const (
	StateOpen        = "open"
	StateRefused     = "refused"
	StateTimeout     = "timeout"
	StateUnreachable = "unreachable"
)

const (
	ProbeTimeout   = 3 * time.Second
	PingCount      = 3
	PingCountLimit = 10
	PingPayload    = "soil network probe"
)

const (
	KindUnknown     = "record kind %q is none of A, AAAA, CNAME, TXT, MX, NS, SRV, PTR"
	AddressMissing  = "%s resolves to no address"
	PortInvalid     = "port %d is outside 1 to 65535"
	CountInvalid    = "count %d is outside 1 to %d"
	EchoUnpermitted = "this host refuses unprivileged ICMP: %w"
)

const (
	ResolveTool          = "resolve"
	PingTool             = "ping"
	ConnectTool          = "connect"
	RouteTool            = "route"
	KindParameter        = "kind"
	ServerParameter      = "server"
	HostParameter        = "host"
	PortParameter        = "port"
	CountParameter       = "count"
	DestinationParameter = "destination"
)

const (
	FixtureDomainName    = "alfa.example."
	FixtureDomainAddress = "192.0.2.7"
	FixtureDomainText    = "bravo text"
)

var Kinds = []string{
	KindAddress,
	KindAddressSix,
	KindCanonical,
	KindText,
	KindMail,
	KindNameServer,
	KindService,
	KindPointer,
}
