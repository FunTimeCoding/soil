package packager

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/system/constant"
	"os"
	"path/filepath"
)

func (p *Packager) WritePKGINFO(archiveHash string) {
	content := renderPKGINFO(
		p.ExecutableName,
		p.PackageVersion,
		p.calculateInstalledSize(),
		archiveHash,
	)
	pkginfoPath := filepath.Join(
		p.ControlDirectory,
		constant.AlpineMetadataFile,
	)
	errors.Panic(os.WriteFile(pkginfoPath, []byte(content), 0644))
}
