package unit

import (
	"github.com/funtimecoding/soil/pkg/math/unit/math_tester"
	"testing"
)

func TestFallingCrossIntegerShortByOne(t *testing.T) {
	math_tester.New(t).AssertFallingCrossInteger(false, 51, 50, 50)
}

func TestFallingCrossIntegerReachedExactly(t *testing.T) {
	math_tester.New(t).AssertFallingCrossInteger(true, 50, 49, 50)
}

func TestFallingCrossIntegerExceedByOne(t *testing.T) {
	math_tester.New(t).AssertFallingCrossInteger(true, 51, 49, 50)
}

func TestFallingCrossIntegerGoAbove(t *testing.T) {
	math_tester.New(t).AssertFallingCrossInteger(false, 49, 51, 50)
}
