package claude_launch

import (
	"bytes"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/goclaude/constant"
	"os"
	"path/filepath"
)

func Program(
	path string,
	name string,
) string {
	for _, directory := range filepath.SplitList(path) {
		candidate := filepath.Join(directory, name)
		i, e := os.Stat(candidate)

		if e != nil || i.IsDir() || i.Mode().Perm()&0o111 == 0 {
			continue
		}

		head := make([]byte, len(constant.ScriptPrefix))
		f, g := os.Open(candidate)

		if g != nil {
			continue
		}

		n, h := f.Read(head)
		errors.LogClose(f)

		if h != nil {
			continue
		}

		if !bytes.Equal(head[:n], []byte(constant.ScriptPrefix)) {
			return candidate
		}
	}

	return ""
}
