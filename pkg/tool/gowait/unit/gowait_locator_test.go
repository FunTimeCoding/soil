package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gowait/wait"
	"github.com/funtimecoding/soil/pkg/tool/gowait/wait/option"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"testing"
	"time"
)

func TestLocatorFindsContainedText(t *testing.T) {
	s := upstream_server.New(t, upstream_server.WithAnswer("alfa ready"))
	o := option.New()
	o.Locator = s.URL
	o.Contains = "ready"
	o.Timeout = 5 * time.Second
	assert.FatalOnError(t, wait.Locator(o))
	assert.Integer(t, 1, s.Count())
}

func TestLocatorWantsText(t *testing.T) {
	o := option.New()
	o.Locator = "http://localhost"
	assert.NotNil(t, wait.Locator(o))
}
