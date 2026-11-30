package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	keepassConstant "github.com/funtimecoding/soil/pkg/keepass/constant"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/system/keychain"
	"github.com/funtimecoding/soil/pkg/tool/gocredentiald"
	gocredentialdConstant "github.com/funtimecoding/soil/pkg/tool/gocredentiald/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocredentiald/option"
	"strings"
)

func main() {
	s := instrument.New(gocredentialdConstant.Identity)
	defer func() { s.Flush(recover()) }()
	a := argument.NewInstance(gocredentialdConstant.Identity)
	a.Web()
	a.Parse()
	o := option.New()
	o.Read(a)
	o.Database = environment.Required(keepassConstant.DatabaseEnvironment)

	if revealed := environment.Optional(
		gocredentialdConstant.RevealedFieldEnvironment,
	); revealed != "" {
		o.RevealedField = strings.Split(revealed, ",")
	}

	if environment.Exists(keepassConstant.PasswordEnvironment) {
		o.Password = environment.Required(keepassConstant.PasswordEnvironment)
	} else {
		o.Password = keychain.Password(gocredentialdConstant.Identity.Name())
	}

	gocredentiald.Run(o, s)
}
