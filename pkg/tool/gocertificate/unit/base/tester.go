package base

import (
	"bytes"
	"github.com/funtimecoding/soil/pkg/tool/gocertificate/unit/key_sink"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/face"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/unit/base"
	"testing"
	"time"
)

type Tester struct {
	Daemon *base.Server
	Client face.Client
	Key    *key_sink.Sink
	Asked  *bytes.Buffer
	Answer string
	Early  bool
	Now    time.Time
	t      *testing.T
}
