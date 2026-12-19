package unit

import (
	"context"
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/system/run/stream/mock_stream"
	"github.com/funtimecoding/soil/pkg/tool/goagentd/unit/service_tester"
	"io"
	"os"
	"testing"
)

func TestInterruptBeforeLaunchKillsAgent(t *testing.T) {
	s := mock_stream.New(nil, true, nil)
	launching := make(chan struct{})
	release := make(chan struct{})
	o := service_tester.New(
		t,
		func(
			context.Context,
			string,
			io.Writer,
			...string,
		) face.Stream {
			close(launching)
			<-release

			return s
		},
	)
	assert.FatalOnError(t, o.Service().Run("romeo"))
	<-launching
	o.Runner.Interrupt()
	close(release)
	o.AwaitDone()
	assert.Integer(t, 1, s.Killed())
}

func TestAgentAlreadyGoneIsNotReported(t *testing.T) {
	r := memory.New()
	stream := mock_stream.New(nil, true, nil)
	stream.Fail(stream.Kill, os.ErrProcessDone)
	t.Cleanup(stream.Close)
	o := service_tester.New(
		t,
		service_tester.Fixed(stream),
		service_tester.WithReporter(r),
	)
	assert.FatalOnError(t, o.Service().Run("sierra"))
	o.Runner.Interrupt()
	o.AwaitDone()
	assert.Count(t, 0, r.Events())
}

func TestKillThatFailsIsReported(t *testing.T) {
	r := memory.New()
	stream := mock_stream.New(nil, true, nil)
	stream.Fail(stream.Kill, errors.New("operation not permitted"))
	t.Cleanup(stream.Close)
	o := service_tester.New(
		t,
		service_tester.Fixed(stream),
		service_tester.WithReporter(r),
	)
	assert.FatalOnError(t, o.Service().Run("tango"))
	o.Runner.Interrupt()
	o.AwaitDone()
	assert.Count(t, 1, r.Events())
}
