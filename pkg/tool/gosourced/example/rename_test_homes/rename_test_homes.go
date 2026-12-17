package rename_test_homes

import (
	"context"
	"fmt"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/example/offline_service"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/packages"
	"os"
)

func RenameTestHomes(x context.Context) {
	if len(os.Args) < 3 {
		fmt.Println("Usage: go run main.go DIRECTORY MODULE")

		return
	}

	directory := os.Args[1]
	module := os.Args[2]
	w, c, closeService := offline_service.New(x)
	defer closeService()
	s := packages.New(w, c)

	for _, relative := range testHomeDirectories(directory, "unit_test") {
		renameTestHome(
			x,
			s,
			directory,
			module,
			relative,
			systemConstant.UnitPath,
		)
	}

	for _, relative := range testHomeDirectories(
		directory,
		"integration_test",
	) {
		if hasGoFiles(directory, relative) {
			renameTestHome(
				x,
				s,
				directory,
				module,
				relative,
				systemConstant.IntegrationPath,
			)

			continue
		}

		moveFacets(x, s, directory, module, relative)
	}
}
