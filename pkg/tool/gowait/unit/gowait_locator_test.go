package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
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
	assert.FatalOnError(t, wait.Locator(t.Context(), o))
	assert.Integer(t, 1, s.Count())
}

func TestInterruptedLocatorReturnsCancellation(t *testing.T) {
	s := upstream_server.New(t, upstream_server.WithAnswer("alfa ready"))
	o := option.New()
	o.Locator = s.URL
	o.Contains = "ready"
	o.Timeout = 5 * time.Second
	x, cancel := context.WithCancel(t.Context())
	cancel()
	assert.True(t, errors.Canceled(wait.Locator(x, o)))
	assert.Integer(t, 0, s.Count())
}

func TestLocatorWantsText(t *testing.T) {
	o := option.New()
	o.Locator = "http://localhost"
	assert.Error(t, wait.Locator(t.Context(), o))
}
