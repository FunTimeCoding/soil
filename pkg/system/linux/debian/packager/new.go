package packager

import (
	"github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/funtimecoding/soil/pkg/system/join"
	"github.com/funtimecoding/soil/pkg/system/linux/debian"
	"path/filepath"
)

func New(
	directory string,
	pathToExecutable string,
	version string,
	name string,
	mail string,
) *Packager {
	architecture := constant.AMD64
	executableName := filepath.Base(pathToExecutable)
	packageName := debian.PackageVersion(
		executableName,
		version,
		1,
		architecture,
	)
	root := filepath.Join(directory, packageName)
	configuration := configurationRoot(root)

	return &Packager{
		Directory:         directory,
		Architecture:      architecture,
		ExecutablePath:    pathToExecutable,
		ExecutableName:    executableName,
		PackageName:       packageName,
		PackageVersion:    version,
		MaintainerName:    name,
		MaintainerMail:    mail,
		Root:              root,
		ConfigurationRoot: configuration,
		UnitRoot:          unitRoot(root),
		ControlFile: join.Absolute(
			configuration,
			constant.DebianControlFile,
		),
		BinaryRoot: binaryRoot(root),
	}
}
