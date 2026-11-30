package service_tester

import (
	"github.com/funtimecoding/soil/pkg/chat/discord/mock_client"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"testing"
)

func New(t *testing.T) *Tester {
	t.Helper()

	return &Tester{
		Discord:  mock_client.New(t, 7, "kilo"),
		Reporter: memory.New(),
		t:        t,
	}
}
