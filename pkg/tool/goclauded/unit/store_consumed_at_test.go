package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/store_tester"
	"testing"
	"time"
)

func TestDrainStampsWhenEntryWasDelivered(t *testing.T) {
	s := store_tester.New(t)
	assert.NoError(
		t,
		s.Store.PushQueue(
			t.Context(),
			"holder",
			"Jade",
			constant.QueueMessage,
			"delivered",
		),
	)
	assert.String(t, "", s.ConsumptionTime("delivered"))
	drained, e := s.Store.DrainQueue(t.Context(), "holder", "Jade")
	assert.NoError(t, e)
	assert.Count(t, 1, drained)
	assert.String(
		t,
		s.Clock()().Format("2006-01-02 15:04:05.999999999-07:00"),
		s.ConsumptionTime("delivered"),
	)
}

func TestPeekLeavesDeliveryStampUnset(t *testing.T) {
	s := store_tester.New(t)
	assert.NoError(
		t,
		s.Store.PushQueue(
			t.Context(),
			"holder",
			"Jade",
			constant.QueueMessage,
			"pending",
		),
	)
	peeked, e := s.Store.PeekQueue(t.Context(), "holder", "Jade")
	assert.NoError(t, e)
	assert.Count(t, 1, peeked)
	assert.String(t, "", s.ConsumptionTime("pending"))
}

func TestDeliveryStampIsUniversal(t *testing.T) {
	s := store_tester.New(t, store_tester.WithZone(time.FixedZone("", 2*60*60)))
	assert.NoError(
		t,
		s.Store.PushQueue(
			t.Context(),
			"holder",
			"Jade",
			constant.QueueMessage,
			"delivered",
		),
	)
	_, e := s.Store.DrainQueue(t.Context(), "holder", "Jade")
	assert.NoError(t, e)
	assert.StringContains(t, "+00:00", s.ConsumptionTime("delivered"))
}
