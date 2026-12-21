package tunnel

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"io"
	"net"
	"sync"
)

func (t *Tunnel) serve(
	y context.Context,
	local net.Conn,
) {
	defer t.group.Done()
	remote, e := t.client.Forward(y, t.target)

	if e != nil {
		errors.Log(e)
		errors.LogReclose(local)

		return
	}

	var once sync.Once
	closeBoth := func() {
		once.Do(
			func() {
				errors.LogReclose(local)
				errors.LogReclose(remote)
			},
		)
	}
	stop := context.AfterFunc(y, closeBoth)
	defer stop()
	var w sync.WaitGroup
	w.Go(
		func() {
			errors.LogCopy(io.Copy(remote, local))
			closeBoth()
		},
	)
	errors.LogCopy(io.Copy(local, remote))
	closeBoth()
	w.Wait()
}
