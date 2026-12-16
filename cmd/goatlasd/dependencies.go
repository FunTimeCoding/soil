package main

import (
	"github.com/funtimecoding/soil/pkg/prometheus"
	prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/dependency"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/face"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/option"
)

func dependencies(o *option.Atlas) {
	if !environment.Exists(prometheusConstant.HostEnvironment) {
		return
	}

	o.Dependency = func() face.DependencySource {
		return dependency.New(
			prometheus.New(
				environment.Required(prometheusConstant.HostEnvironment),
				environment.FallbackInteger(
					prometheusConstant.PortEnvironment,
					0,
				),
				!environment.Exists(prometheusConstant.InsecureEnvironment),
				environment.Optional(prometheusConstant.UserEnvironment),
				environment.Optional(prometheusConstant.PasswordEnvironment),
			),
		)
	}
}
