package reshape_tester

import (
	"encoding/json"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/assert/fixture"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/funtimecoding/soil/pkg/tool/gonetbox/reshape"
)

func (o *Tester) Reshape(name string) map[string]any {
	o.t.Helper()
	content, e := reshape.Reshape(
		[]byte(fixture.Read(systemConstant.NetBoxSchemaPath, name)),
	)
	assert.FatalOnError(o.t, e)
	var result map[string]any
	assert.FatalOnError(o.t, json.Unmarshal(content, &result))

	return result
}
