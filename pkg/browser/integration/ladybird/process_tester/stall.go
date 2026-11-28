package process_tester

import "golang.org/x/sys/unix"

func (p *Tester) Stall(pid int) {
	p.t.Helper()

	if e := unix.Kill(pid, unix.SIGSTOP); e != nil {
		p.t.Fatalf("stop %d: %v", pid, e)
	}
}
