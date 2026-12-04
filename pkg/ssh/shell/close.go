package shell

import (
	"errors"
	soilErrors "github.com/funtimecoding/soil/pkg/errors"
	"golang.org/x/crypto/ssh"
)

func (s *Shell) Close() {
	release(s.input)
	release(s.session)
	var missing *ssh.ExitMissingError

	if e := s.session.Wait(); !errors.As(e, &missing) {
		soilErrors.LogOnError(e)
	}
}
