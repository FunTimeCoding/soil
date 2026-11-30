package goupload

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/build"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/gitlab/packages"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/web"
	"net/http"
	"path/filepath"
)

func Run(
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
			status, body := web.PutFile(
				l,
				headers,
				system.MustReadBytesUnsafe(p),
			)

			if status != http.StatusCreated {
				return fmt.Errorf("upload failed: %d %s", status, body)
			}
		}
	}

	if runs == 0 {
		return fmt.Errorf("no archive uploaded")
	}

	return nil
}
