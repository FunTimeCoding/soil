package configuration_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/generative/model_context_configuration"
	"github.com/funtimecoding/soil/pkg/system"
	"path/filepath"
	"testing"
)

func Configuration(t *testing.T) *model_context_configuration.Configuration {
	t.Helper()
	d := t.TempDir()
	system.SaveFile(
		filepath.Join(d, constant.ModelContextConfigurationFile),
		constant.FixtureModelContextConfiguration,
	)
	result, e := model_context_configuration.Read(d)
	assert.NoError(t, e)

	return result
}
