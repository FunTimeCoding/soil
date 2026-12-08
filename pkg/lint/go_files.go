package lint

import (
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/lint/option"
	"github.com/funtimecoding/soil/pkg/source"
	"github.com/funtimecoding/soil/pkg/system/writer"
	"github.com/funtimecoding/soil/pkg/vfs"
	"io/fs"
	"strings"
)

func goFiles(
	v fs.FS,
	paths []string,
	o *option.Lint,
) []string {
	var result []string

	for _, p := range paths {
		if !InScope(o, p) {
			continue
		}

		if o.Skipped(p) {
			if o.Verbose {
				writer.Print(o.Trace, "Skip go file: %s\n", p)
			}

			continue
		}

		if !strings.HasSuffix(p, soil.GoExtension) {
			continue
		}

		if source.IsGeneratedHeader(vfs.ReadString(v, p)) {
			if o.Verbose {
				writer.Print(o.Trace, "Skip generated file: %s\n", p)
			}

			continue
		}

		if o.Verbose {
			writer.Print(o.Trace, "Select go file: %s\n", p)
		}

		result = append(result, p)
	}

	return result
}
