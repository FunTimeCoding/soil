package service_tester

import (
	"archive/zip"
	"bytes"
	"github.com/funtimecoding/soil/pkg/assert"
	"testing"
)

func ZippedLog(
	t *testing.T,
	content string,
) []byte {
	t.Helper()
	var result bytes.Buffer
	w := zip.NewWriter(&result)
	f, e := w.Create("alfa")
	assert.NoError(t, e)
	_, e = f.Write([]byte(content))
	assert.NoError(t, e)
	assert.NoError(t, w.Close())

	return result.Bytes()
}
