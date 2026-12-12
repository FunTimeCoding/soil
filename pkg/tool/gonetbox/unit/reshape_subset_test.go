package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gonetbox/unit/reshape_tester"
	"testing"
)

func TestSubsetKeepsListedResourcesOnly(t *testing.T) {
	schema := reshape_tester.New(t)
	v := schema.Reshape("subset.json")
	assert.True(t, schema.Has(v, "paths", "/api/dcim/devices/"))
	assert.False(t, schema.Has(v, "paths", "/api/circuits/circuits/"))
}
