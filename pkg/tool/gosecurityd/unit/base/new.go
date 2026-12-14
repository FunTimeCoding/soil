package base

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	debianMock "github.com/funtimecoding/soil/pkg/vulnerability/debian/mock_client"
	nvdMock "github.com/funtimecoding/soil/pkg/vulnerability/national_database/mock_client"
	"testing"
)

func New(t *testing.T) *Server {
	t.Helper()
	result := &Server{
		NationalDatabase: nvdMock.New(),
		SecurityTracker:  debianMock.New(),
		ExtendedTracker:  debianMock.New(),
		Reporter:         memory.New(),
		t:                t,
	}
	result.option = result.Option()
	result.served = model_context_server.New(t, &result.option.Web)

	return result
}
