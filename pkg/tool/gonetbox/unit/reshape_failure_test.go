package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gonetbox/unit/reshape_tester"
	"testing"
)

func TestFailureResponsesDropped(t *testing.T) {
	schema := reshape_tester.New(t)
	v := schema.Value(
		schema.Reshape("failure.json"),
		"paths",
		"/api/dcim/devices/",
		"post",
		"responses",
	)
	assert.True(t, schema.Has(v, "201"))
	assert.False(t, schema.Has(v, "400"))
	assert.False(t, schema.Has(v, "500"))
}
