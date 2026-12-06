package source

import (
	"bytes"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/source/constant"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"io"
	"os"
)

func IsGeneratedFile(path string) bool {
	f, e := os.Open(path)

	if e != nil {
		return false
	}

	defer errors.LogClose(f)
	var content []byte
	chunk := make([]byte, constant.GeneratedBytes)

	for {
		n, g := f.Read(chunk)
		content = append(content, chunk[:n]...)

		if g == io.EOF {
			return IsGeneratedHeader(string(content))
		}

		if g != nil {
			return false
		}

		lines := content[:bytes.LastIndex(content, []byte(stringsConstant.Unix))+1]

		if headerClosed(lines) {
			return IsGeneratedHeader(string(lines))
		}
	}
}
