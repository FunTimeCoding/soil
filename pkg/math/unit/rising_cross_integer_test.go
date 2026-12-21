package unit

import (
	"github.com/funtimecoding/soil/pkg/math/unit/math_tester"
	"testing"
)

func TestRisingCrossInteger(t *testing.T) {
	m := math_tester.New(t)
	m.AssertRisingCrossInteger(false, 52, 51, 50)
	m.AssertRisingCrossInteger(false, 51, 50, 50)
	m.AssertRisingCrossInteger(false, 51, 49, 50)
	m.AssertRisingCrossInteger(true, 49, 51, 50)
}
