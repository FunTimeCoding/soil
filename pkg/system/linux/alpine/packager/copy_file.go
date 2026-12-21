package packager

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"io"
	"os"
)

func copyFile(
	source string,
	destination string,
) {
	sourceFile, e := os.Open(source)
	errors.Panic(e)
	defer errors.PanicClose(sourceFile)
	destinationFile, f := os.Create(destination)
	errors.Panic(f)
	defer errors.PanicClose(destinationFile)
	_, g := io.Copy(destinationFile, sourceFile)
	errors.Panic(g)
	errors.Panic(destinationFile.Sync())
}
