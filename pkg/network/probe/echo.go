package probe

import (
	"github.com/funtimecoding/soil/pkg/network/constant"
	"golang.org/x/net/icmp"
	"net"
	"net/netip"
	"time"
)

func (p *Probe) echo(
	c *icmp.PacketConn,
	a netip.Addr,
	sequence int,
) (time.Duration, bool) {
	_, protocol, request, reply := echoKind(a)
	m := icmp.Message{
		Type: request,
		Body: &icmp.Echo{
			ID:   sequence,
			Seq:  sequence,
			Data: []byte(constant.PingPayload),
		},
	}
	b, e := m.Marshal(nil)

	if e != nil {
		return 0, false
	}

	start := time.Now()

	if _, f := c.WriteTo(b, &net.UDPAddr{IP: a.AsSlice()}); f != nil {
		return 0, false
	}

	if c.SetReadDeadline(start.Add(p.timeout)) != nil {
		return 0, false
	}

	buffer := make([]byte, 1500)

	for {
		n, _, g := c.ReadFrom(buffer)

		if g != nil {
			return 0, false
		}

		answer, h := icmp.ParseMessage(protocol, buffer[:n])

		if h != nil || answer.Type != reply {
			continue
		}

		if echo, okay := answer.Body.(*icmp.Echo); okay && echo.Seq == sequence {
			return time.Since(start), true
		}
	}
}
