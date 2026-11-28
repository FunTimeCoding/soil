package process_tester

import "golang.org/x/sys/unix"

func (p *Tester) Alive(pid int) bool {
	return unix.Kill(pid, 0) == nil
}
