package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/time/clock_tester"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/certificate_filter"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/unit/service_tester"
	"testing"
)

func TestCertificatesRefuseLimitOfZero(t *testing.T) {
	v := service_tester.New(t, service_tester.WithClock(clock_tester.Window)).
		Chain()
	_, e := v.Certificates(certificate_filter.New().Limit(0))
	assert.True(t, validation.Is(e))
}

func TestCertificatesCapAtLimit(t *testing.T) {
	v := service_tester.New(t, service_tester.WithClock(clock_tester.Window)).
		Chain()
	result, e := v.Certificates(certificate_filter.New().Limit(1))
	assert.FatalOnError(t, e)
	assert.Count(t, 1, result)
}
