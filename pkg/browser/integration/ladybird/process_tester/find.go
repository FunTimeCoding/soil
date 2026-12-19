package process_tester

import (
	"github.com/funtimecoding/soil/pkg/system/run"
	"strconv"
	"strings"
)

func (p *Tester) find(pattern string) int {
	p.t.Helper()
	r := run.New().NoPanic()
	output := r.Start(p.t.Context(), "pgrep", "-f", pattern)

	if r.Error != nil {
		p.t.Fatalf("no process matches %q: %v", pattern, r.Error)
	}

	pid, e := strconv.Atoi(strings.Fields(output)[0])

	if e != nil {
		p.t.Fatalf("pgrep answered %q: %v", output, e)
	}

	return pid
}
