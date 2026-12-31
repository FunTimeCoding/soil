package gocertificate

import (
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gocertificate/constant"
	gocertificatedConstant "github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/face"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/client"
	"github.com/spf13/cobra"
)

func checkCommand(
	t *terminal.Terminal,
	c face.Client,
) *cobra.Command {
	p := &client.GetCheckParams{}
	var port int
	var serverName string
	var upgrade string
	result := &cobra.Command{
		Use:   constant.CheckUsage,
		Short: "Show the certificate an endpoint presents and whether it holds",
		Args:  cobra.ExactArgs(1),
		Run: func(
			o *cobra.Command,
			arguments []string,
		) {
			p.Host = arguments[0]
			p.Port = &port
			p.ServerName = &serverName
			p.Starttls = &upgrade
			t.EmitValue(c.CheckCertificate(o.Context(), p))
		},
	}
	f := result.Flags()
	f.IntVar(
		&port,
		constant.PortFlag,
		gocertificatedConstant.DefaultPort,
		"Port to dial",
	)
	f.StringVar(
		&serverName,
		constant.ServerNameFlag,
		"",
		"Name to ask for, when it is not the host",
	)
	f.StringVar(
		&upgrade,
		constant.UpgradeFlag,
		"",
		"Protocol to upgrade first: smtp or postgres",
	)

	return result
}
