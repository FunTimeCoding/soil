package shell

import (
	"golang.org/x/crypto/ssh"
	"io"
)

func New(
	session *ssh.Session,
	input io.WriteCloser,
) *Shell {
	return &Shell{session: session, input: input}
}
