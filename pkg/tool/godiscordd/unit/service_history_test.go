package unit

import (
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/unit/service_tester"
	"testing"
	"time"
)

func TestHistoryWithoutSinceNewest(t *testing.T) {
	o := service_tester.New(t)

	for i := range 5 {
		o.Discord.AddMessage(5, snowflake.ID(i+1), "m")
	}

	result, truncated, e := o.Service().History(t.Context(), 5, time.Time{}, 3)
	assert.FatalOnError(t, e)
	assert.Integer(t, 0, truncated)
	assert.Count(t, 3, result)
	assert.Any(t, snowflake.ID(3), result[0].Identifier)
}

func TestHistorySinceTruncatedToNewest(t *testing.T) {
	o := service_tester.New(t)
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	for i := range 5 {
		o.Discord.AddMessage(
			5,
			snowflake.New(start.Add(time.Duration(i)*time.Minute)),
			"m",
		)
	}

	result, truncated, e := o.Service().History(
		t.Context(),
		5,
		start.Add(time.Minute),
		2,
	)
	assert.FatalOnError(t, e)
	assert.Integer(t, 2, truncated)
	assert.Count(t, 2, result)
	assert.Any(t, snowflake.New(start.Add(3*time.Minute)), result[0].Identifier)
}
