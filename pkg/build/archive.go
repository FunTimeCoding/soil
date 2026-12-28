package build

import (
	"archive/zip"
	"fmt"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/system"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
	"path/filepath"
)

func Archive(
	directory string,
	name string,
	systemArchitecture string,
) {
	sourceFile := GuessBinaryPath(directory, name, systemArchitecture)
	console.Format("Source file: %s\n", sourceFile)
	archiveName := fmt.Sprintf("%s-%s.zip", name, systemArchitecture)
	console.Format("Archive name: %s\n", archiveName)
	archive := system.Create(
		filepath.Join(directory, systemConstant.Temporary, archiveName),
	)
	defer errors.PanicClose(archive)
	w := zip.NewWriter(archive)
	defer errors.PanicClose(w)
	f := system.Open(sourceFile)
	defer errors.PanicClose(f)
	system.ZipAdd(w, f, archivedName(name, systemArchitecture))
}
