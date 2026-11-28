package ladybird

import (
	"errors"
	"os/exec"
	"syscall"
)

func signaledExit(e error) error {
	if exit, okay := errors.AsType[*exec.ExitError](e); okay &&
		exit.Sys().(syscall.WaitStatus).Signaled() {
		return nil
	}

	return e
}
