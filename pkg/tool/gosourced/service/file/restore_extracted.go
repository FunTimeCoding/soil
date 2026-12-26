package file

import (
	"bytes"
	"github.com/dave/dst"
	"github.com/dave/dst/decorator"
	"github.com/dave/dst/decorator/resolver/gopackages"
	"github.com/funtimecoding/soil/pkg/source/imports"
	"github.com/funtimecoding/soil/pkg/source/resolve"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/workspace/view"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/change_sink"
	"golang.org/x/tools/go/packages"
	"path/filepath"
)

func restoreExtracted(
	v *view.View,
	directory string,
	file *dst.File,
	path string,
	out *change_sink.Sink,
) error {
	restorer := decorator.NewRestorerWithImports(
		constant.StandalonePath,
		gopackages.WithConfig(
			filepath.Dir(path),
			packages.Config{BuildFlags: resolve.TagFlags(v.Tags(directory))},
		),
	)
	var buffer bytes.Buffer

	if e := restorer.Fprint(&buffer, file); e != nil {
		return e
	}

	out.Write(path, imports.JoinBlock(buffer.Bytes()))

	return nil
}
