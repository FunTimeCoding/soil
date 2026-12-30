package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/kubernetes/account_verifier"
	"github.com/funtimecoding/soil/pkg/strings/split"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd"
	gosecretdConstant "github.com/funtimecoding/soil/pkg/tool/gosecretd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/option"
	"github.com/funtimecoding/soil/pkg/web/face"
)

func main() {
	interrupt.RunDaemon(
		func(x context.Context) {
			s := instrument.New(x, gosecretdConstant.Identity)
			defer func() { s.Flush(recover()) }()
			a := argument.NewInstance(gosecretdConstant.Identity)
			a.Web()
			a.Metric()
			a.Parse()
			o := option.New()
			o.Metric.Address = a.MetricAddress()
			o.Read(a)
			o.AuthorityMount = environment.Optional(
				gosecretdConstant.AuthorityMountEnvironment,
			)

			if environment.Exists(gosecretdConstant.AuthorityCallerEnvironment) {
				caller := split.Comma(
					environment.Required(
						gosecretdConstant.AuthorityCallerEnvironment,
					),
				)
				o.AuthorityVerifier = func() face.TokenVerifier {
					return account_verifier.NewServiceAccount(
						gosecretdConstant.Identity.Name(),
						caller,
					)
				}
			}

			gosecretd.Run(x, o, s)
		},
	)
}
