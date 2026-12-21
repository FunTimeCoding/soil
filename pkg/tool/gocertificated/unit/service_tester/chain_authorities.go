package service_tester

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/domain/certificate_authority"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/service"
)

func ChainAuthorities(v *service.Service) (*certificate_authority.Authority, *certificate_authority.Authority) {
	root, e := v.Authority(constant.RootAuthority)
	errors.Panic(e)
	cluster, f := v.Authority(constant.FixtureClusterAuthority)
	errors.Panic(f)

	return certificate_authority.New(root.Material()),
		certificate_authority.New(cluster.Material())
}
