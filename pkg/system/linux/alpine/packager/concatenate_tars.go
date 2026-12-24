package packager

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/system/constant"
	"os"
	"path/filepath"
)

func (p *Packager) ConcatenateTars() {
	controlPath := filepath.Join(p.WorkDirectory, constant.AlpineControlFile)
	archivePath := filepath.Join(p.WorkDirectory, constant.AlpineArchiveFile)
	output, e := os.Create(p.OutputFile)
	errors.Panic(e)
	defer errors.PanicClose(output)
	appendFile(output, controlPath)
	appendFile(output, archivePath)
}
