package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gonetbox/unit/reshape_tester"
	"testing"
)

func TestPruneKeepsSchemasReachedFromPaths(t *testing.T) {
	schema := reshape_tester.New(t)
	v := schema.Reshape("prune.json")
	assert.True(t, schema.Has(v, "components", "schemas", "Alfa"))
	assert.True(t, schema.Has(v, "components", "schemas", "Bravo"))
	assert.True(t, schema.Has(v, "components", "schemas", "Charlie"))
	assert.False(t, schema.Has(v, "components", "schemas", "Delta"))
}
