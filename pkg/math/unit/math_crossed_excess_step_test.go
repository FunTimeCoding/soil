package unit

import (
	"github.com/funtimecoding/soil/pkg/math/unit/math_tester"
	"testing"
)

func TestCrossedExcessStepNoChange(t *testing.T) {
	math_tester.New(t).AssertCrossedExcessStep(false, 100, 100, 100, 10)
}

func TestCrossedExcessStepNinePercent(t *testing.T) {
	math_tester.New(t).AssertCrossedExcessStep(false, 100, 109, 100, 10)
}

func TestCrossedExcessStepTenPercent(t *testing.T) {
	math_tester.New(t).AssertCrossedExcessStep(true, 100, 110, 100, 10)
}

func TestCrossedExcessStepElevenPercent(t *testing.T) {
	math_tester.New(t).AssertCrossedExcessStep(true, 100, 111, 100, 10)
}

func TestCrossedExcessStepNineteenPercent(t *testing.T) {
	math_tester.New(t).AssertCrossedExcessStep(true, 100, 119, 100, 10)
}

func TestCrossedExcessStepTwentyPercent(t *testing.T) {
	math_tester.New(t).AssertCrossedExcessStep(true, 100, 120, 100, 10)
}

func TestCrossedExcessStepTwentyOnePercent(t *testing.T) {
	math_tester.New(t).AssertCrossedExcessStep(true, 100, 121, 100, 10)
}

func TestCrossedExcessStepNinePercentFromHundredTen(t *testing.T) {
	math_tester.New(t).AssertCrossedExcessStep(false, 110, 119, 100, 10)
}

func TestCrossedExcessStepTenPercentFromHundredTen(t *testing.T) {
	math_tester.New(t).AssertCrossedExcessStep(true, 110, 120, 100, 10)
}

func TestCrossedExcessStepElevenPercentFromHundredTen(t *testing.T) {
	math_tester.New(t).AssertCrossedExcessStep(true, 110, 121, 100, 10)
}

func TestCrossedExcessStepRealFigures(t *testing.T) {
	math_tester.New(t).AssertCrossedExcessStep(
		true,
		661399.2-1,
		661399.2,
		601272,
		10,
	)
}
