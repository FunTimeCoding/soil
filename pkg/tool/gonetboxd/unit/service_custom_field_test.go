package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/unit/service_tester"
	"testing"
)

func TestTextFieldOnServices(t *testing.T) {
	o := service_tester.New(t)
	v, e := o.Service().CreateCustomField(
		t.Context(),
		"echo",
		"",
		"text",
		[]string{"service"},
		"",
	)
	assert.FatalOnError(t, e)
	assert.String(t, "text", v.Kind)
	assert.Strings(t, []string{"ipam.service"}, v.ObjectTypes)
}

func TestTextFieldRefusesChoiceSet(t *testing.T) {
	_, e := service_tester.New(t).Service().CreateCustomField(
		t.Context(),
		"echo",
		"",
		"text",
		nil,
		"alfa",
	)
	assert.True(t, validation.Is(e))
}

func TestSelectionFieldNeedsChoiceSet(t *testing.T) {
	_, e := service_tester.New(t).Service().CreateCustomField(
		t.Context(),
		"echo",
		"",
		"",
		nil,
		"",
	)
	assert.True(t, validation.Is(e))
}

func TestCustomFieldRefusesUnknownKindAndObject(t *testing.T) {
	s := service_tester.New(t).Service()
	_, e := s.CreateCustomField(t.Context(), "echo", "", "date", nil, "")
	assert.True(t, validation.Is(e))
	_, f := s.CreateCustomField(
		t.Context(),
		"echo",
		"",
		"text",
		[]string{"rack"},
		"",
	)
	assert.True(t, validation.Is(f))
}
