package unit

import (
	"context"
	"errors"
	"fmt"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/telemetry"
	"testing"
)

func TestOutcomeOfNothingRecoveredIsSuccess(t *testing.T) {
	assert.String(t, "success", telemetry.Outcome(nil))
}

func TestOutcomeOfCancellationIsInterrupted(t *testing.T) {
	assert.String(
		t,
		"interrupted",
		telemetry.Outcome(fmt.Errorf("list: %w", context.Canceled)),
	)
}

func TestOutcomeOfOtherPanicIsError(t *testing.T) {
	assert.String(t, "error", telemetry.Outcome(errors.New("alfa")))
	assert.String(t, "error", telemetry.Outcome("bravo"))
}
