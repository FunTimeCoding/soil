package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/external/child_process/output_log"
	"io"
	"os"
	"testing"
	"time"
)

func TestLineWithoutNewlineIsFlushedAfterTimeout(t *testing.T) {
	reader, writer, e := os.Pipe()
	assert.NoError(t, e)
	defer errors.PanicClose(reader)
	l := output_log.New(writer, "alfa", 0, 4)
	_, f := l.Write([]byte("partial"))
	assert.NoError(t, f)
	time.Sleep(50 * time.Millisecond)
	assert.NoError(t, writer.Close())
	output, g := io.ReadAll(reader)
	assert.NoError(t, g)
	assert.StringContains(t, "partial\n", string(output))
}
