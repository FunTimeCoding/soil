package outage_server

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"testing"
)

type Server struct {
	t *testing.T
	r *memory.Memory
}
