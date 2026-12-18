package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/generative/unit/stop_tester"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"testing"
)

func TestModelContextServerStopEndsStreamableStream(t *testing.T) {
	s := stop_tester.New(t)
	session := s.Initialize()
	assert.True(t, session != "")
	stream := s.OpenStream(webConstant.ModelContextPath, session)
	defer errors.LogClose(stream.Body)
	s.ExpectQuickStop()
}

func TestModelContextServerStopEndsEventStream(t *testing.T) {
	s := stop_tester.New(t)
	stream := s.OpenStream(webConstant.EventPath, "")
	defer errors.LogClose(stream.Body)
	s.ExpectQuickStop()
}
