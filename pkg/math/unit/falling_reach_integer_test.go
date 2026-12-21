package unit

import (
	"github.com/funtimecoding/soil/pkg/math/unit/math_tester"
	"testing"
)

func TestFallingReachIntegerShortByOne(t *testing.T) {
	math_tester.New(t).AssertFallingReachInteger(false, 52, 51, 50)
}

func TestFallingReachIntegerReachedExactly(t *testing.T) {
	math_tester.New(t).AssertFallingReachInteger(true, 51, 50, 50)
}

func TestFallingReachIntegerExceedByOne(t *testing.T) {
	math_tester.New(t).AssertFallingReachInteger(true, 51, 49, 50)
}

func TestFallingReachIntegerRiseAbove(t *testing.T) {
	math_tester.New(t).AssertFallingReachInteger(false, 49, 51, 50)
}
