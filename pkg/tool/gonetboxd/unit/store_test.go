package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/unit/store_tester"
	"testing"
)

func TestStoreRoundTrip(t *testing.T) {
	s := store_tester.New(t)
	first, e := s.SetLabel(t.Context(), "dcim.device", 7, "owner", "admin")
	errors.Panic(e)
	assert.String(t, "admin", first.Value)
	second, e := s.SetLabel(
		t.Context(),
		"dcim.device",
		7,
		"owner",
		"operations",
	)
	errors.Panic(e)
	assert.String(t, "operations", second.Value)
	_, e = s.SetLabel(t.Context(), "dcim.device", 7, "backup", "nightly")
	errors.Panic(e)
	_, e = s.SetLabel(
		t.Context(),
		"virtualization.virtualmachine",
		7,
		"owner",
		"web",
	)
	errors.Panic(e)
	labels, e := s.Labels(t.Context(), "dcim.device", 7)
	errors.Panic(e)
	assert.Integer(t, 2, len(labels))
	assert.String(t, "backup", labels[0].Key)
	assert.String(t, "operations", labels[1].Value)
	errors.Panic(s.RemoveLabel(t.Context(), "dcim.device", 7, "backup"))
	assert.Error(t, s.RemoveLabel(t.Context(), "dcim.device", 7, "backup"))
	labels, e = s.Labels(t.Context(), "dcim.device", 7)
	errors.Panic(e)
	assert.Integer(t, 1, len(labels))
}
