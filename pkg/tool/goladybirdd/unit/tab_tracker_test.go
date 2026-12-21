package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/response"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/unit/tab_tracker_tester"
	"testing"
	"time"
)

func TestTabTrackerClosedTabDueAfterDelay(t *testing.T) {
	o := tab_tracker_tester.New(t, 15*time.Second)
	m := o.Map
	m.Observe(tab_tracker_tester.Load("alfa", "https://a.example/page"))
	m.Observe(
		tab_tracker_tester.Request("alfa", "https://tracker.test/pixel", false),
	)
	m.Observe(tab_tracker_tester.Load("bravo", "about:blank"))
	m.Observe(tab_tracker_tester.Destroyed("alfa"))
	o.Advance(14 * time.Second)
	assert.Count(t, 0, m.Due())
	o.Advance(time.Second)
	assert.Strings(
		t,
		[]string{"https://a.example", "https://tracker.test"},
		m.Due(),
	)
	assert.Count(t, 0, m.Due())
}

func TestTabTrackerAbsentTabDueAfterDelay(t *testing.T) {
	o := tab_tracker_tester.New(t, 15*time.Second)
	m := o.Map
	m.Observe(tab_tracker_tester.Load("alfa", "https://a.example/"))
	m.Observe(tab_tracker_tester.Load("bravo", "https://b.example/"))
	m.Observe(
		tab_tracker_tester.Request("frame", "https://tracker.test/pixel", false),
	)
	bravo := response.NewContext("bravo", "https://b.example/")
	bravo.Children = []*response.Context{
		response.NewContext("frame", "https://tracker.test/"),
	}
	m.CloseAbsent(m.Tracked(), []*response.Context{bravo})
	assert.False(t, m.Open("a.example"))
	assert.True(t, m.Open("b.example"))
	o.Advance(15 * time.Second)
	assert.Strings(t, []string{"https://a.example"}, m.Due())
}

func TestTabTrackerTabLoadedAfterTrackedNotClosed(t *testing.T) {
	m := tab_tracker_tester.New(t, time.Second).Map
	known := m.Tracked()
	m.Observe(tab_tracker_tester.Load("alfa", "https://a.example/"))
	m.CloseAbsent(known, nil)
	assert.True(t, m.Open("a.example"))
}

func TestTabTrackerOpenHoldsParentAndSubdomain(t *testing.T) {
	m := tab_tracker_tester.New(t, time.Second).Map
	m.Observe(tab_tracker_tester.Load("alfa", "https://www.example.com/"))
	assert.True(t, m.Open("www.example.com"))
	assert.True(t, m.Open("example.com"))
	assert.True(t, m.Open("cdn.www.example.com"))
	assert.False(t, m.Open("notexample.com"))
	assert.False(t, m.Open("other.example"))
	m.Observe(tab_tracker_tester.Destroyed("alfa"))
	assert.False(t, m.Open("www.example.com"))
}

func TestTabTrackerCleanerTabExcluded(t *testing.T) {
	o := tab_tracker_tester.New(t, time.Second)
	m := o.Map
	m.MarkCleaner("cleaner")
	m.Observe(tab_tracker_tester.Load("cleaner", "https://a.example/"))
	assert.False(t, m.Open("a.example"))
	assert.True(
		t,
		m.Observe(
			tab_tracker_tester.Request("cleaner", "https://a.example/", true),
		),
	)
	assert.False(
		t,
		m.Observe(
			tab_tracker_tester.Request("alfa", "https://a.example/", true),
		),
	)
	m.Observe(tab_tracker_tester.Destroyed("cleaner"))
	o.Advance(time.Second)
	assert.Count(t, 0, m.Due())
	assert.False(t, m.Cleaner("cleaner"))
}
