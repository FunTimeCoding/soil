package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/netbox"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/fixture"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"testing"
)

func TestChoiceSetSendsValueLabelPairs(t *testing.T) {
	r := fixture.NewRecorder()
	s := fixture.NewServer(r)
	defer s.Close()
	c := netbox.New(
		locator.New("netbox.example.org"),
		"token",
		netbox.WithServer(s.URL),
	)
	defer c.Close()
	v, e := c.CreateChoiceSet(t.Context(), "alfa", []string{"bravo", "charlie"})
	assert.FatalOnError(t, e)
	assert.Any(
		t,
		map[string]any{
			"name": "alfa",
			"extra_choices": []any{
				[]any{"bravo", "bravo"},
				[]any{"charlie", "charlie"},
			},
		},
		r.Created,
	)
	assert.Strings(t, []string{"bravo", "charlie"}, v.Choices)
}

func TestSelectionFieldTargetsDevicesAndVirtualMachines(t *testing.T) {
	r := fixture.NewRecorder()
	s := fixture.NewServer(r)
	defer s.Close()
	c := netbox.New(
		locator.New("netbox.example.org"),
		"token",
		netbox.WithServer(s.URL),
	)
	defer c.Close()
	v, e := c.CreateSelectionField(
		t.Context(),
		"delta",
		"",
		"alfa",
		[]string{constant.DeviceObject, constant.VirtualMachineObject},
	)
	assert.FatalOnError(t, e)
	assert.Any(
		t,
		map[string]any{
			"name": "delta",
			"type": "multiselect",
			"object_types": []any{
				"dcim.device",
				"virtualization.virtualmachine",
			},
			"choice_set": float64(1),
		},
		r.Created,
	)
	assert.String(t, "alfa", v.ChoiceSet)
	assert.String(t, "multiselect", v.Kind)
}

func TestTextFieldOnServicesCarriesNoChoiceSet(t *testing.T) {
	r := fixture.NewRecorder()
	s := fixture.NewServer(r)
	defer s.Close()
	c := netbox.New(
		locator.New("netbox.example.org"),
		"token",
		netbox.WithServer(s.URL),
	)
	defer c.Close()
	_, e := c.CreateTextField(
		t.Context(),
		"echo",
		"Echo",
		[]string{constant.ServiceObject},
	)
	assert.FatalOnError(t, e)
	assert.Any(
		t,
		map[string]any{
			"name":         "echo",
			"label":        "Echo",
			"type":         "text",
			"object_types": []any{"ipam.service"},
		},
		r.Created,
	)
}

func TestAddedChoiceSetChoiceSentWithWholeList(t *testing.T) {
	r := fixture.NewRecorder()
	s := fixture.NewServer(r)
	defer s.Close()
	c := netbox.New(
		locator.New("netbox.example.org"),
		"token",
		netbox.WithServer(s.URL),
	)
	defer c.Close()
	_, e := c.AddChoiceSetChoice(t.Context(), "alfa", "delta")
	assert.FatalOnError(t, e)
	assert.Any(
		t,
		map[string]any{
			"extra_choices": []any{
				[]any{"bravo", "bravo"},
				[]any{"charlie", "charlie"},
				[]any{"delta", "delta"},
			},
		},
		r.Patched,
	)
}

func TestPresentChoiceSetChoiceAddedWithoutWrite(t *testing.T) {
	r := fixture.NewRecorder()
	s := fixture.NewServer(r)
	defer s.Close()
	c := netbox.New(
		locator.New("netbox.example.org"),
		"token",
		netbox.WithServer(s.URL),
	)
	defer c.Close()
	v, e := c.AddChoiceSetChoice(t.Context(), "alfa", "bravo")
	assert.FatalOnError(t, e)
	assert.Nil(t, r.Patched)
	assert.Strings(t, []string{"bravo", "charlie"}, v.Choices)
}

func TestRemovedChoiceSetChoiceSentWithRestOfList(t *testing.T) {
	r := fixture.NewRecorder()
	s := fixture.NewServer(r)
	defer s.Close()
	c := netbox.New(
		locator.New("netbox.example.org"),
		"token",
		netbox.WithServer(s.URL),
	)
	defer c.Close()
	_, e := c.RemoveChoiceSetChoice(t.Context(), "alfa", "bravo")
	assert.FatalOnError(t, e)
	assert.Any(
		t,
		map[string]any{"extra_choices": []any{[]any{"charlie", "charlie"}}},
		r.Patched,
	)
}

func TestAbsentChoiceSetChoiceRemovedWithoutWrite(t *testing.T) {
	r := fixture.NewRecorder()
	s := fixture.NewServer(r)
	defer s.Close()
	c := netbox.New(
		locator.New("netbox.example.org"),
		"token",
		netbox.WithServer(s.URL),
	)
	defer c.Close()
	v, e := c.RemoveChoiceSetChoice(t.Context(), "alfa", "delta")
	assert.FatalOnError(t, e)
	assert.Nil(t, r.Patched)
	assert.Strings(t, []string{"bravo", "charlie"}, v.Choices)
}
