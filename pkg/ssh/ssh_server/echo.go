package ssh_server

import (
	"errors"
	soilErrors "github.com/funtimecoding/soil/pkg/errors"
	"golang.org/x/crypto/ssh"
	"io"
)

func echo(c ssh.Channel) {
	if _, e := io.Copy(c, c); e != nil && !errors.Is(e, io.EOF) {
		soilErrors.LogOnError(e)
	}
}
