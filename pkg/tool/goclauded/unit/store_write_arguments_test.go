package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/queue"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/store_tester"
	"testing"
)

func TestSendMessageLeavesEntriesUntouched(t *testing.T) {
	s := store_tester.New(t)
	s.AddSession("first", "Frost", nil, "2026-09-01 10:00:00+00:00")
	v := queue.New("first", "Frost", constant.QueueMessage, "hotel")
	m, e := s.Store.SendMessage(
		t.Context(),
		"Dale",
		"Frost",
		"hotel",
		[]*queue.Entry{v},
	)
	assert.NoError(t, e)
	assert.Integer(t, 0, int(v.Identifier))
	assert.Nil(t, v.MessageIdentifier)
	drained, f := s.Store.DrainQueue(t.Context(), "first", "Frost")
	assert.NoError(t, f)
	assert.Count(t, 1, drained)
	assert.Integer(t, int(m.Identifier), int(*drained[0].MessageIdentifier))
}

func TestSendPulseLeavesEntryUntouched(t *testing.T) {
	s := store_tester.New(t)
	s.AddSession("first", "Frost", nil, "2026-09-01 10:00:00+00:00")
	v := queue.New("first", "Frost", constant.QueueMessage, "india")
	assert.NoError(
		t,
		s.Store.SendPulse(t.Context(), "first", "Dale", "india", v),
	)
	assert.Integer(t, 0, int(v.Identifier))
}

func TestSendNotificationLeavesEntryUntouched(t *testing.T) {
	s := store_tester.New(t)
	s.AddSession("first", "Frost", nil, "2026-09-01 10:00:00+00:00")
	v := queue.New("first", "Frost", constant.QueueMessage, "juliett")
	assert.NoError(
		t,
		s.Store.SendNotification(
			t.Context(),
			"first",
			"Frost",
			"Dale",
			"juliett",
			v,
		),
	)
	assert.Integer(t, 0, int(v.Identifier))
}

func TestSetLabelAnswersReplacedValues(t *testing.T) {
	s := store_tester.New(t)
	s.AddSession("first", "Frost", nil, "2026-09-01 10:00:00+00:00")
	_, e := s.Store.SetLabel(
		t.Context(),
		"first",
		constant.FixtureLabelKey,
		[]string{"kilo"},
	)
	assert.NoError(t, e)
	old, f := s.Store.SetLabel(
		t.Context(),
		"first",
		constant.FixtureLabelKey,
		[]string{"lima"},
	)
	assert.NoError(t, f)
	assert.Strings(t, []string{"kilo"}, old)
}
