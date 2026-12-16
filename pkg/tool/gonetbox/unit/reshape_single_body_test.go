package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gonetbox/unit/reshape_tester"
	"testing"
)

func TestSingleOrListBodyBecomesObject(t *testing.T) {
	schema := reshape_tester.New(t)
	v := schema.Reshape("single_body.json")
	assert.Any(
		t,
		map[string]any{"$ref": "#/components/schemas/Alfa"},
		schema.Value(
			v,
			"paths",
			"/api/dcim/devices/",
			"post",
			"requestBody",
			"content",
			"application/json",
			"schema",
		),
	)
}

func TestOtherChoiceBodyStays(t *testing.T) {
	schema := reshape_tester.New(t)
	v := schema.Reshape("single_body.json")
	assert.True(
		t,
		schema.Has(
			v,
			"paths",
			"/api/dcim/devices/",
			"put",
			"requestBody",
			"content",
			"application/json",
			"schema",
			"oneOf",
		),
	)
}
