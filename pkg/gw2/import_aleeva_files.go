package gw2

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/gw2/constant"
	"github.com/funtimecoding/soil/pkg/system"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/funtimecoding/soil/pkg/system/join"
)

func ImportAleevaFiles(
	home string,
	temporary string,
) {
	downloads := system.HomePath(home, systemConstant.DownloadsPath)

	for _, file := range system.FilesMatching(
		downloads,
		constant.MembersPrefix,
	) {
		source := join.Absolute(downloads, file)
		destination := join.Absolute(
			temporary,
			fmt.Sprintf(
				"%s%s%s",
				constant.AleevaPrefix,
				dateFromMembersFile(file),
				constant.NotationSuffix,
			),
		)
		console.Format("Import: %s => %s\n", source, destination)
		system.Move(source, destination)
	}
}
