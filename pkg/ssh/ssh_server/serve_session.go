package ssh_server

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"golang.org/x/crypto/ssh"
)

func (s *Server) serveSession(
	c ssh.Channel,
	requests <-chan *ssh.Request,
) {
	defer s.group.Done()

	for r := range requests {
		switch {
		case r.Type == "pty-req":
			errors.LogOnError(r.Reply(true, nil))
		case r.Type == "shell":
			errors.LogOnError(r.Reply(true, nil))
			s.group.Add(1)
			go s.runShell(c)
		case r.Type == "subsystem" && string(r.Payload[4:]) == "sftp":
			errors.LogOnError(r.Reply(true, nil))
			serveSftp(c)

			return
		default:
			errors.LogOnError(r.Reply(false, nil))
		}
	}

	release(c)
}
