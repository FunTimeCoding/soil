package unit

import (
	"github.com/funtimecoding/soil/pkg/math/unit/math_tester"
	"testing"
)

func TestFallingReachFloatShortByOne(t *testing.T) {
	math_tester.New(t).AssertFallingReachFloat(false, 52, 51, 50)
}

func TestFallingReachFloatReachedExactly(t *testing.T) {
	math_tester.New(t).AssertFallingReachFloat(true, 51, 50, 50)
}

func TestFallingReachFloatExceedByOne(t *testing.T) {
	math_tester.New(t).AssertFallingReachFloat(true, 51, 49, 50)
}

func TestFallingReachFloatRiseAbove(t *testing.T) {
	math_tester.New(t).AssertFallingReachFloat(false, 49, 51, 50)
}
