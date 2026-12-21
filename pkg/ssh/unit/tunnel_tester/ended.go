package tunnel_tester

import (
	"net"
	"time"
)

func (o *Tester) Ended(c net.Conn) error {
	o.t.Helper()

	if e := c.SetReadDeadline(time.Now().Add(time.Second)); e != nil {
		return e
	}

	_, result := c.Read(make([]byte, 1))

	return result
}
