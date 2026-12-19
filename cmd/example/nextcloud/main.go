package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/nextcloud"
	"github.com/funtimecoding/soil/pkg/system"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/funtimecoding/soil/pkg/system/join"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			n := nextcloud.NewEnvironment()
			defer n.Close()

			if false {
				n.MustStatus(x)
				console.Line("success")
			}

			if false {
				for _, f := range n.MustReadDirectory("/") {
					console.Format(
						"Name: %s, IsDir: %t, Size: %d\n",
						f.Name(),
						f.IsDir(),
						f.Size(),
					)
				}
			}

			if false {
				n.MustDownloadFile(
					"example.png",
					join.Absolute(
						system.Home(),
						systemConstant.DownloadsPath,
						"example.png",
					),
				)
			}

			if false {
				n.MustUploadFile(
					"example2.png",
					join.Absolute(system.Home(), systemConstant.DownloadsPath),
					"example.png",
				)
			}
		},
	)
}
