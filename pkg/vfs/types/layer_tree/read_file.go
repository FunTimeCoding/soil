package layer_tree

import (
	"bytes"
	"github.com/funtimecoding/soil/pkg/vfs/constant"
	"io/fs"
)

func (t *Tree) ReadFile(name string) ([]byte, error) {
	if !fs.ValidPath(name) {
		return nil, pathError(constant.OperationRead, name, fs.ErrInvalid)
	}

	result, e := t.layer.Read(t.absolute(name))

	if e != nil {
		return nil, pathError(constant.OperationRead, name, e)
	}

	return bytes.Clone(result), nil
}
