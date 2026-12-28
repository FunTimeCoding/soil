package service_tester

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/client/mock_client"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/face"
	"testing"
	"time"
)

func New(
	t *testing.T,
	o ...Option,
) *Tester {
	t.Helper()
	result := &Tester{
		Logs:     t.TempDir(),
		Raid:     mock_client.New(),
		Reporter: memory.New(),
		Time:     time.Now(),
		t:        t,
	}
	result.client = func() face.Client { return result.Raid }

	for _, f := range o {
		f(result)
	}

	return result
}
