package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/web"
	"net/http"
	"testing"
	"time"
)

func TestServerLimitsRequestHeader(t *testing.T) {
	assert.Duration(
		t,
		10*time.Second,
		web.Server(http.NotFoundHandler(), "").ReadHeaderTimeout,
	)
}
