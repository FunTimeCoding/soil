package ssh_server

import (
	"github.com/funtimecoding/soil/pkg/errors"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
	"golang.org/x/crypto/ssh"
	"io"
	"net"
	"strconv"
	"sync"
)

func (s *Server) serveForward(n ssh.NewChannel) {
	defer s.group.Done()
	var p forwardPayload

	if e := ssh.Unmarshal(n.ExtraData(), &p); e != nil {
		errors.Log(n.Reject(ssh.ConnectionFailed, e.Error()))

		return
	}

	target, f := net.Dial(
		systemConstant.Transmission,
		net.JoinHostPort(p.Host, strconv.Itoa(int(p.Port))),
	)

	if f != nil {
		errors.Log(n.Reject(ssh.ConnectionFailed, f.Error()))

		return
	}

	channel, requests, g := n.Accept()

	if g != nil {
		errors.LogReclose(target)

		return
	}

	go ssh.DiscardRequests(requests)
	var once sync.Once
	closeBoth := func() {
		once.Do(
			func() {
				errors.LogReclose(channel)
				errors.LogReclose(target)
			},
		)
	}
	var w sync.WaitGroup
	w.Go(
		func() {
			errors.LogCopy(io.Copy(target, channel))
			closeBoth()
		},
	)
	errors.LogCopy(io.Copy(channel, target))
	closeBoth()
	w.Wait()
}
