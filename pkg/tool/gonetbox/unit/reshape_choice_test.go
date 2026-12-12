package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gonetbox/constant"
	"github.com/funtimecoding/soil/pkg/tool/gonetbox/unit/reshape_tester"
	"testing"
)

func TestNullLeavesEnumChoices(t *testing.T) {
	schema := reshape_tester.New(t)
	v := schema.At(
		schema.Reshape("choice.json"),
		"components",
		"schemas",
		"Alfa",
		"properties",
	)
	assert.Any(t, []any{"active"}, schema.At(v, "status", "enum"))
	assert.Any(
		t,
		[]any{"bravo"},
		schema.At(v, "kind", "properties", constant.ValueKey, "enum"),
	)
}

func TestTextOnlyChoiceBecomesText(t *testing.T) {
	schema := reshape_tester.New(t)
	v := schema.At(
		schema.Reshape("choice.json"),
		"components",
		"schemas",
		"Alfa",
		"properties",
	)
	assert.False(t, schema.Has(v, "name", "oneOf"))
	assert.Any(t, "string", schema.At(v, "name", "type"))
	assert.True(t, schema.Has(v, "mixed", "oneOf"))
}

func TestIdentifierOrReferenceBecomesIdentifier(t *testing.T) {
	schema := reshape_tester.New(t)
	v := schema.At(
		schema.Reshape("choice.json"),
		"components",
		"schemas",
		"Alfa",
		"properties",
	)
	assert.False(t, schema.Has(v, "site", "oneOf"))
	assert.Any(t, "integer", schema.At(v, "site", "type"))
	assert.Any(t, "int64", schema.At(v, "site", "format"))
	assert.Any(t, "integer", schema.At(v, "tags", "items", "type"))
	assert.True(t, schema.Has(v, "port", "oneOf"))
}
