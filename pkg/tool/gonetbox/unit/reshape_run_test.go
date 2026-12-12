package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/assert/fixture"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/funtimecoding/soil/pkg/tool/gonetbox/reshape"
	"github.com/funtimecoding/soil/pkg/tool/gonetbox/reshape/option"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunWritesReshapedSchema(t *testing.T) {
	o := option.New()
	o.Source = fixture.Path(systemConstant.NetBoxSchemaPath, "subset.json")
	o.Output = filepath.Join(t.TempDir(), "reshaped.json")
	assert.FatalOnError(t, reshape.Run(o))
	content, e := os.ReadFile(o.Output)
	assert.FatalOnError(t, e)
	assert.True(t, strings.Contains(string(content), "/api/dcim/devices/"))
	assert.False(t, strings.Contains(string(content), "/api/circuits/"))
}

func TestRunMissingSourceFails(t *testing.T) {
	o := option.New()
	o.Source = filepath.Join(t.TempDir(), "absent.json")
	o.Output = filepath.Join(t.TempDir(), "reshaped.json")
	assert.Error(t, reshape.Run(o))
}
