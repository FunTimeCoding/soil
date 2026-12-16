package terminal_tester

import "testing"

func NewRunner(t *testing.T) *Runner {
	return &Runner{t: t}
}
