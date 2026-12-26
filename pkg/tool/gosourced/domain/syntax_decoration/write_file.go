package syntax_decoration

import (
	"bytes"
	"github.com/dave/dst"
	"github.com/dave/dst/decorator"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/change_sink"
)

func WriteFile(
	file *dst.File,
	path string,
	out *change_sink.Sink,
) error {
	var buffer bytes.Buffer

	if e := decorator.Fprint(&buffer, file); e != nil {
		return e
	}

	out.Write(path, buffer.Bytes())

	return nil
}
