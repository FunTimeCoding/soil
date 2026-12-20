package main

import (
	nextcloudConstant "github.com/funtimecoding/soil/pkg/nextcloud/constant"
	"github.com/funtimecoding/soil/pkg/nextcloud/face"
	"github.com/funtimecoding/soil/pkg/nextcloud/usage/client"
	"github.com/funtimecoding/soil/pkg/system/environment"
	godashboarddConstant "github.com/funtimecoding/soil/pkg/tool/godashboardd/constant"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/types/board_definition"
)

func usageClient(b *board_definition.Definition) func() face.UsageClient {
	return func() face.UsageClient {
		if !b.HasWidget(godashboarddConstant.NextcloudWidget) {
			return nil
		}

		target := b.Connection.Nextcloud

		return client.New(
			target.Host,
			target.Port,
			target.Secure,
			environment.Required(nextcloudConstant.TokenEnvironment),
		)
	}
}
