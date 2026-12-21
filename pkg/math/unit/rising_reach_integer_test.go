package unit

import (
	"github.com/funtimecoding/soil/pkg/math/unit/math_tester"
	"testing"
)

func TestRisingReachIntegerShortByOne(t *testing.T) {
	math_tester.New(t).AssertRisingReachInteger(false, 48, 49, 50)
}

func TestRisingReachIntegerReachedExactly(t *testing.T) {
	math_tester.New(t).AssertRisingReachInteger(true, 49, 50, 50)
}

func TestRisingReachIntegerExceedByOne(t *testing.T) {
	math_tester.New(t).AssertRisingReachInteger(true, 49, 51, 50)
}

func TestRisingReachIntegerDipBelow(t *testing.T) {
	math_tester.New(t).AssertRisingReachInteger(false, 51, 49, 50)
}
