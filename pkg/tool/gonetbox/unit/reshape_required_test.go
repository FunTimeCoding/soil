package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gonetbox/unit/reshape_tester"
	"testing"
)

func TestOptionalFieldsLeaveRequired(t *testing.T) {
	schema := reshape_tester.New(t)
	assert.Any(
		t,
		[]any{"id", "name"},
		schema.Value(
			schema.Reshape("required.json"),
			"components",
			"schemas",
			"Alfa",
			"required",
		),
	)
}

func TestBinaryImageLosesNullable(t *testing.T) {
	schema := reshape_tester.New(t)
	v := schema.Value(
		schema.Reshape("required.json"),
		"components",
		"schemas",
		"Alfa",
		"properties",
	)
	assert.False(t, schema.Has(v, "front_image", "nullable"))
	assert.True(t, schema.Has(v, "bravo_image", "nullable"))
}

func TestHandSetRequiredLists(t *testing.T) {
	schema := reshape_tester.New(t)
	v := schema.Value(schema.Reshape("required.json"), "components", "schemas")
	assert.Any(
		t,
		[]any{"id", "url", "display", "name"},
		schema.Value(v, "Device", "required"),
	)
	assert.Any(
		t,
		[]any{"id", "url", "display"},
		schema.Value(v, "BriefModule", "required"),
	)
}
