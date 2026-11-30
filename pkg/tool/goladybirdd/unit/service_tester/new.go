package service_tester

import (
	ladybirdMock "github.com/funtimecoding/soil/pkg/browser/ladybird/mock_client"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	gocredentialdMock "github.com/funtimecoding/soil/pkg/tool/gocredentiald/client/mock_client"
	"testing"
)

func New(t *testing.T) *Tester {
	t.Helper()

	return &Tester{
		Client:     ladybirdMock.New(t),
		Credential: gocredentialdMock.New(t),
		Reporter:   memory.New(),
		t:          t,
	}
}
