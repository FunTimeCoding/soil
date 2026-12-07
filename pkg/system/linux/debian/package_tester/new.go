package package_tester

import "testing"

func New(t *testing.T) *Tester {
	return &Tester{t: t}
}
