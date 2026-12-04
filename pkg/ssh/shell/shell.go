package shell

import (
	"golang.org/x/crypto/ssh"
	"io"
)

type Shell struct {
	session *ssh.Session
	input   io.WriteCloser
}
