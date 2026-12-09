package catalog

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/constant"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/types/dashboard"
	"go.yaml.in/yaml/v4"
	"path/filepath"
	"strings"
)

func Load(directory string) []*dashboard.Dashboard {
	var result []*dashboard.Dashboard

	for _, f := range system.ReadDirectory(directory) {
		name := f.Name()

		if f.IsDir() || filepath.Ext(name) != constant.FileExtension {
			continue
		}

		d := dashboard.New(strings.TrimSuffix(name, constant.FileExtension))
		errors.PanicOnError(
			yaml.Load(
				system.MustReadBytesUnsafe(filepath.Join(directory, name)),
				d,
				yaml.WithKnownFields(),
			),
		)
		errors.PanicOnError(validIdentifier(d.Identifier))
		errors.PanicOnError(d.Validate())
		result = append(result, d)
	}

	if len(result) == 0 {
		errors.PanicOnError(
			fmt.Errorf("no dashboard files in directory: %s", directory),
		)
	}

	errors.PanicOnError(singleHome(result))

	return result
}
