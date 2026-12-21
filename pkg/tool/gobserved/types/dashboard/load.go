package dashboard

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"go.yaml.in/yaml/v4"
	"path/filepath"
	"strings"
)

func Load(directory string) []*Dashboard {
	var result []*Dashboard

	for _, f := range system.ReadDirectory(directory) {
		name := f.Name()

		if f.IsDir() || filepath.Ext(name) != constant.FileExtension {
			continue
		}

		d := New(strings.TrimSuffix(name, constant.FileExtension))
		errors.Panic(
			yaml.Load(
				system.MustReadBytesUnsafe(filepath.Join(directory, name)),
				d,
				yaml.WithKnownFields(),
			),
		)
		errors.Panic(validIdentifier(d.Identifier))
		errors.Panic(d.Validate())
		result = append(result, d)
	}

	if len(result) == 0 {
		errors.Panic(
			fmt.Errorf("no dashboard files in directory: %s", directory),
		)
	}

	errors.Panic(singleHome(result))

	return result
}
