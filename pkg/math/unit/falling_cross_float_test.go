package unit

import (
	"github.com/funtimecoding/soil/pkg/math/unit/math_tester"
	"testing"
)

func TestFallingCrossFloatShortByOne(t *testing.T) {
	math_tester.New(t).AssertFallingCrossFloat(false, 51, 50, 50)
}

func TestFallingCrossFloatReachedExactly(t *testing.T) {
	math_tester.New(t).AssertFallingCrossFloat(true, 50, 49, 50)
}

func TestFallingCrossFloatExceedByOne(t *testing.T) {
	math_tester.New(t).AssertFallingCrossFloat(true, 51, 49, 50)
}

func TestFallingCrossFloatGoAbove(t *testing.T) {
	math_tester.New(t).AssertFallingCrossFloat(false, 49, 51, 50)
}
