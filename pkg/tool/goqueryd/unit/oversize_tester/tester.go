package oversize_tester

import "testing"

type Tester struct {
	t               *testing.T
	tokenLimit      int
	embedTokenLimit int
}
