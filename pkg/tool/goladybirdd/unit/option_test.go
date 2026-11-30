package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/option"
	"testing"
)

func TestOptionDefaultsReachNoRealProfile(t *testing.T) {
	o := option.New()
	assert.String(t, "", o.ProfilePath)
	assert.True(t, o.Headless)
	assert.NotNil(t, o.Client)
}
