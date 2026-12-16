package unit

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/caller_left"
	"testing"
)

func TestCancellationPanicIsInterrupted(t *testing.T) {
	assert.True(t, errors.Interrupted(context.Canceled))
	assert.True(t, errors.Interrupted(fmt.Errorf("list: %w", context.Canceled)))
	assert.True(t, errors.Interrupted(caller_left.New(context.Canceled)))
}

func TestOtherPanicIsNotInterrupted(t *testing.T) {
	assert.False(t, errors.Interrupted(nil))
	assert.False(t, errors.Interrupted("boom"))
	assert.False(t, errors.Interrupted(context.DeadlineExceeded))
}
