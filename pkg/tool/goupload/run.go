package goupload

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/build"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/gitlab/packages"
	"github.com/funtimecoding/soil/pkg/system"
	"path/filepath"
)

func Run(
	x context.Context,
	directory string,
	locator string,
	project string,
	tag string,
	headers map[string]string,
) error {
	var runs int

	for _, name := range build.OutputDirectories(directory) {
		for _, systemArchitecture := range build.SystemArchitectures() {
			p := build.GuessArchivePath(directory, name, systemArchitecture)

			if p == "" {
				continue
			}

			runs++
			file := filepath.Base(p)
			console.Format("Archive: %s\n", file)
			l := packages.UploadLink(locator, project, name, tag, file)
			console.Format("Link: %s\n", l)

			if e := upload(
				x,
				l,
				headers,
				system.MustReadBytesUnsafe(p),
			); e != nil {
				return e
			}
		}
	}

	if runs == 0 {
		return fmt.Errorf("no archive uploaded")
	}

	return nil
}
