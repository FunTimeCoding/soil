package run

import "os/exec"

func CommandExists(name string) bool {
	_, e := exec.LookPath(name)

	return e == nil
}
