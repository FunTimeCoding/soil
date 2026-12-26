package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/unit/store_tester"
	"testing"
)

func TestGroupedLabelsGroupsByObject(t *testing.T) {
	s := store_tester.New(t)
	_, e := s.SetLabel(t.Context(), "dcim.device", 7, "owner", "admin")
	errors.Panic(e)
	_, e = s.SetLabel(t.Context(), "dcim.device", 7, "backup", "nightly")
	errors.Panic(e)
	_, e = s.SetLabel(t.Context(), "dcim.device", 9, "owner", "operations")
	errors.Panic(e)
	_, e = s.SetLabel(
		t.Context(),
		"virtualization.virtualmachine",
		7,
		"owner",
		"web",
	)
	errors.Panic(e)
	grouped, f := s.GroupedLabels(t.Context(), "dcim.device", []int64{7, 9})
	errors.Panic(f)
	assert.Integer(t, 2, len(grouped))
	assert.Integer(t, 2, len(grouped[7]))
	assert.String(t, "backup", grouped[7][0].Key)
	assert.String(t, "owner", grouped[7][1].Key)
	assert.Integer(t, 1, len(grouped[9]))
	assert.String(t, "operations", grouped[9][0].Value)
}

func TestGroupedLabelsSkipsUnrequestedObjects(t *testing.T) {
	s := store_tester.New(t)
	_, e := s.SetLabel(t.Context(), "dcim.device", 7, "owner", "admin")
	errors.Panic(e)
	_, e = s.SetLabel(t.Context(), "dcim.device", 9, "owner", "operations")
	errors.Panic(e)
	grouped, f := s.GroupedLabels(t.Context(), "dcim.device", []int64{7})
	errors.Panic(f)
	assert.Integer(t, 1, len(grouped))
	assert.Integer(t, 0, len(grouped[9]))
}

func TestGroupedLabelsEmptyRequest(t *testing.T) {
	s := store_tester.New(t)
	_, e := s.SetLabel(t.Context(), "dcim.device", 7, "owner", "admin")
	errors.Panic(e)
	grouped, f := s.GroupedLabels(t.Context(), "dcim.device", nil)
	errors.Panic(f)
	assert.Integer(t, 0, len(grouped))
}
