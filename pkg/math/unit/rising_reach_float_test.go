package unit

import (
	"github.com/funtimecoding/soil/pkg/math/unit/math_tester"
	"testing"
)

func TestRisingReachFloatShortByOne(t *testing.T) {
	math_tester.New(t).AssertRisingReachFloat(false, 48, 49, 50)
}

func TestRisingReachFloatReachedExactly(t *testing.T) {
	math_tester.New(t).AssertRisingReachFloat(true, 49, 50, 50)
}

func TestRisingReachFloatExceedByOne(t *testing.T) {
	math_tester.New(t).AssertRisingReachFloat(true, 49, 51, 50)
}

func TestRisingReachFloatDipBelow(t *testing.T) {
	math_tester.New(t).AssertRisingReachFloat(false, 51, 49, 50)
}
