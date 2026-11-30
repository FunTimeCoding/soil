package packager

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/system/constant"
	"os"
	"path/filepath"
)

func New(
	directory string,
	pathToExecutable string,
	version string,
) *Packager {
	executableName := filepath.Base(pathToExecutable)
	packageVersion := fmt.Sprintf("%s-r%s", version, constant.AlpineRelease)
	packageName := fmt.Sprintf("%s-%s.apk", executableName, packageVersion)
	work := filepath.Join(
		os.TempDir(),
		fmt.Sprintf("gopackageapk-%s", executableName),
	)

	return &Packager{
		Directory:        directory,
		ExecutablePath:   pathToExecutable,
		ExecutableName:   executableName,
		PackageVersion:   packageVersion,
		PackageName:      packageName,
		WorkDirectory:    work,
		ControlDirectory: filepath.Join(work, constant.AlpineControlDirectory),
		ArchiveDirectory: filepath.Join(work, "data"),
		OutputFile:       filepath.Join(directory, packageName),
	}
}
