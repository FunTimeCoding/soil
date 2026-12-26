package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/certificate_check"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/unit/observer_tester"
	"testing"
	"time"
)

func TestServedCertificateReadPerEndpoint(t *testing.T) {
	o := observer_tester.New(t).
		Present("1a", time.Unix(1800000000, 0), true, false)
	o.Observer.Poll(t.Context())
	assert.Float(
		t,
		1800000000,
		o.Sample(constant.ServedMetric, map[string]string{"serial": "1a"}),
	)
	assert.Float(t, 1, o.Sample(constant.VerifiedMetric, nil))
	assert.Float(t, 1, o.Sample(constant.AnsweredMetric, nil))
	o.Present("2b", time.Unix(1900000000, 0), false, true)
	o.Observer.Poll(t.Context())
	assert.Float(
		t,
		-1,
		o.Sample(constant.ServedMetric, map[string]string{"serial": "1a"}),
	)
	assert.Float(
		t,
		1900000000,
		o.Sample(constant.ServedMetric, map[string]string{"serial": "2b"}),
	)
	assert.Float(t, 1, o.Sample(constant.VerifiedMetric, nil))
}

func TestUnverifiedCertificateReadsZero(t *testing.T) {
	o := observer_tester.New(t).
		Present("1a", time.Unix(1800000000, 0), false, false)
	o.Observer.Poll(t.Context())
	assert.Float(t, 0, o.Sample(constant.VerifiedMetric, nil))
	assert.Float(t, 1, o.Sample(constant.AnsweredMetric, nil))
}

func TestSilentEndpointReadsUnansweredAlone(t *testing.T) {
	o := observer_tester.New(t)
	o.Check.Failure = "connection refused"
	o.Observer.Poll(t.Context())
	assert.Float(t, 0, o.Sample(constant.AnsweredMetric, nil))
	assert.Float(t, -1, o.Sample(constant.VerifiedMetric, nil))
	assert.Count(t, 0, o.Reporter.Events())
}

func TestAwayAtlasLeavesItsLastEndpointsRead(t *testing.T) {
	o := observer_tester.New(t).
		Present("1a", time.Unix(1800000000, 0), true, false)
	o.Observer.Poll(t.Context())
	o.Endpoints = nil
	o.ListFailure = unavailable.Format("goatlasd unreachable")
	o.Check = certificate_check.NewCheck("alfa.example", 8443, "", "")
	o.Observer.Poll(t.Context())
	assert.Float(t, 0, o.Sample(constant.AnsweredMetric, nil))
	assert.Count(t, 0, o.Reporter.Events())
}

func TestRefusedEndpointListReported(t *testing.T) {
	o := observer_tester.New(t)
	o.ListFailure = unexpected.Format("list refused")
	o.Observer.Poll(t.Context())
	assert.Count(t, 1, o.Reporter.Events())
}

func TestEndpointGoneFromAtlasLeavesSeries(t *testing.T) {
	o := observer_tester.New(t).
		Present("1a", time.Unix(1800000000, 0), true, false)
	o.Observer.Poll(t.Context())
	o.Endpoints = nil
	o.Observer.Poll(t.Context())
	assert.Float(t, -1, o.Sample(constant.AnsweredMetric, nil))
}

func TestFailedCheckKeepsLastReadings(t *testing.T) {
	o := observer_tester.New(t).
		Present("1a", time.Unix(1800000000, 0), true, false)
	o.Observer.Poll(t.Context())
	o.Check = nil
	o.Failure = unexpected.Format("store closed")
	o.Observer.Poll(t.Context())
	assert.Float(t, 1, o.Sample(constant.AnsweredMetric, nil))
	assert.Count(t, 1, o.Reporter.Events())
}

func TestInterruptedPollKeepsLastReadings(t *testing.T) {
	o := observer_tester.New(t).
		Present("1a", time.Unix(1800000000, 0), true, false)
	o.Observer.Poll(t.Context())
	x, cancel := context.WithCancel(t.Context())
	cancel()
	o.Check = certificate_check.NewCheck("alfa.example", 8443, "", "")
	o.Observer.Poll(x)
	assert.Float(t, 1, o.Sample(constant.AnsweredMetric, nil))
}
