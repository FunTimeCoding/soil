package oversize_tester

import (
	"math"
	"testing"
)

func New(
	t *testing.T,
	o ...Option,
) *Tester {
	t.Helper()
	result := &Tester{t: t, tokenLimit: 5, embedTokenLimit: math.MaxInt}

	for _, p := range o {
		p(result)
	}

	return result
}
