package main

import (
	"github.com/funtimecoding/soil/pkg/kubernetes/argocd"
	"github.com/funtimecoding/soil/pkg/kubernetes/face"
	"github.com/funtimecoding/soil/pkg/system/environment"
	godashboarddConstant "github.com/funtimecoding/soil/pkg/tool/godashboardd/constant"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/types/board_definition"
)

func argocdClient(b *board_definition.Definition) func() face.ArgocdClient {
	return func() face.ArgocdClient {
		if !b.HasWidget(godashboarddConstant.ArgocdWidget) {
			return nil
		}

		target := b.Connection.Argocd

		return argocd.New(
			target.Host,
			target.Port,
			target.Secure,
			environment.Required(godashboarddConstant.ArgocdTokenEnvironment),
		)
	}
}
