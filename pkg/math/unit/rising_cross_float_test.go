package unit

import (
	"github.com/funtimecoding/soil/pkg/math/unit/math_tester"
	"testing"
)

func TestRisingCrossFloat(t *testing.T) {
	m := math_tester.New(t)
	m.AssertRisingCrossFloat(false, 52, 51, 50)
	m.AssertRisingCrossFloat(false, 51, 50, 50)
	m.AssertRisingCrossFloat(false, 51, 49, 50)
	m.AssertRisingCrossFloat(true, 49, 51, 50)
}
