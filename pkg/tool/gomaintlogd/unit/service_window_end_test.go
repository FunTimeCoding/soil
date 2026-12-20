package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/types/entry_filter"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/unit/service_tester"
	"testing"
	"time"
)

func TestEntryWindowKeepsStartAndExcludesEnd(t *testing.T) {
	at := time.Date(2026, 10, 25, 0, 30, 0, 0, time.UTC)
	s := service_tester.New(t).Service
	v := service_tester.Sample()
	v.Timestamp = at
	assert.FatalOnError(t, s.Add(v))
	ending, e := s.Entries(entry_filter.New().Start(at.Add(-time.Hour)).End(at))
	assert.FatalOnError(t, e)
	assert.Count(t, 0, ending)
	starting, f := s.Entries(
		entry_filter.New().Start(at).End(at.Add(time.Hour)),
	)
	assert.FatalOnError(t, f)
	assert.Count(t, 1, starting)
}
