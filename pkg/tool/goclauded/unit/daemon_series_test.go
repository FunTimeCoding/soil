package unit

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/metric/document_collector"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/base"
	"github.com/prometheus/client_golang/prometheus"
	"testing"
)

func TestDaemonRegistersItsDocumentSeries(t *testing.T) {
	var held prometheus.AlreadyRegisteredError
	assert.True(
		t,
		errors.As(
			base.New(t).DaemonRegistry().Register(document_collector.New(nil)),
			&held,
		),
	)
}
