package tunnel

import (
	"context"
	"net"
)

func (t *Tunnel) accept(
	y context.Context,
	l net.Listener,
) {
	defer t.group.Done()

	for {
		c, e := l.Accept()

		if e != nil {
			return
		}

		t.group.Add(1)
		go t.serve(y, c)
	}
}
