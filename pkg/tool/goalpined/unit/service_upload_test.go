package unit

import (
	"bytes"
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goalpined/unit/service_tester"
	"testing"
)

func TestCancelledUploadStillIndexes(t *testing.T) {
	o := service_tester.New(t)
	x, cancel := context.WithCancel(t.Context())
	cancel()
	assert.FatalOnError(
		t,
		o.Service.Upload(
			x,
			"v3.21",
			"main",
			"x86_64",
			"a.apk",
			bytes.NewReader(service_tester.PackageBytes(t)),
		),
	)
	assert.Count(t, 1, o.Indexer.Directories)
}
