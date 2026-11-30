package secure_shell

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

func KnownHosts(path string) ssh.HostKeyCallback {
	result, e := knownhosts.New(path)
	errors.PanicOnError(e)

	return result
}
