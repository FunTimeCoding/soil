package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/time/interval"
	"testing"
	"time"
)

func TestIntervalContainsItsStart(t *testing.T) {
	i := interval.New(
		time.Date(2030, time.January, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2030, time.January, 2, 0, 0, 0, 0, time.UTC),
	)
	assert.True(t, i.Contains(i.Start))
}

func TestIntervalExcludesItsEnd(t *testing.T) {
	i := interval.New(
		time.Date(2030, time.January, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2030, time.January, 2, 0, 0, 0, 0, time.UTC),
	)
	assert.False(t, i.Contains(i.End))
	assert.True(t, i.Contains(i.End.Add(-time.Nanosecond)))
}

func TestIntervalExcludesBeforeItsStart(t *testing.T) {
	i := interval.New(
		time.Date(2030, time.January, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2030, time.January, 2, 0, 0, 0, 0, time.UTC),
	)
	assert.False(t, i.Contains(i.Start.Add(-time.Nanosecond)))
}

func TestIntervalDuration(t *testing.T) {
	i := interval.New(
		time.Date(2030, time.January, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2030, time.January, 2, 6, 0, 0, 0, time.UTC),
	)
	assert.Duration(t, 30*time.Hour, i.Duration())
}
