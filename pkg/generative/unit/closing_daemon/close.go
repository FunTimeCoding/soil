package closing_daemon

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors"
	"net"
	"time"
)

func (d *Daemon) Close() {
	d.Closed = true
	c, e := net.DialTimeout(
		"tcp",
		fmt.Sprintf("127.0.0.1:%d", d.port()),
		200*time.Millisecond,
	)

	if e == nil {
		d.Answering = true
		errors.PanicClose(c)
	}
}
