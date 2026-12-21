package ladybird

import (
	"github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/errors"
	"golang.org/x/sys/unix"
	"time"
)

func (c *Client) stopDriver() {
	if c.driver == nil {
		return
	}

	group := -1 * c.driver.Pid()
	errors.Log(unix.Kill(group, unix.SIGTERM))
	exited := make(chan error, 1)
	go func() { exited <- c.driver.Wait() }()

	select {
	case e := <-exited:
		errors.Log(signaledExit(e))
	case <-time.After(constant.LadybirdDriverStop):
		errors.Log(unix.Kill(group, unix.SIGKILL))
		errors.Log(signaledExit(<-exited))
	}

	c.driver = nil
}
