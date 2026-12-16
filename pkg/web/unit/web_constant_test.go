package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"testing"
)

func TestConstant(t *testing.T) {
	assert.String(t, "Accept-Language", constant.AcceptLanguageHeader)
	assert.String(t, "User-Agent", constant.UserAgentHeader)
	assert.String(t, "image/x-icon", constant.Icon)
	assert.String(t, "method", constant.FormMethod)
	assert.String(t, "/shutdown", constant.ShutdownPath)
}
