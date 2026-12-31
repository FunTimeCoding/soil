package gocertificate

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gocertificate/constant"
	gocertificatedConstant "github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/face"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/client"
	"github.com/spf13/cobra"
)

func requestCommand(
	t *terminal.Terminal,
	c face.Client,
) *cobra.Command {
	var commonName string
	var domain []string
	var address []string
	var year int
	result := &cobra.Command{
		Use:   constant.RequestUsage,
		Short: "Open a request for an intermediate whose key the vault makes",
		Args:  cobra.ExactArgs(1),
		Run: func(
			o *cobra.Command,
			arguments []string,
		) {
			b := client.PostAuthorityRequestJSONRequestBody{
				Name:            arguments[0],
				CommonName:      &commonName,
				PermittedDomain: domain,
				ValidYear:       &year,
			}

			if len(address) > 0 {
				b.PermittedAddress = &address
			}

			r, e := c.RequestAuthority(o.Context(), b)

			if e != nil {
				t.Exitln(e)

				return
			}

			t.EmitValue(newRequestSummary(r), nil)
		},
	}
	f := result.Flags()
	f.StringVar(
		&commonName,
		constant.CommonNameFlag,
		"",
		"Name of the intermediate",
	)
	f.StringSliceVar(
		&domain,
		constant.DomainFlag,
		nil,
		"Domain it may issue for, with everything below it",
	)
	f.StringSliceVar(
		&address,
		constant.AddressFlag,
		nil,
		"Network it may issue for, such as 192.0.2.0/24",
	)
	f.IntVar(
		&year,
		constant.YearFlag,
		gocertificatedConstant.IntermediateValidityYear,
		"Years the intermediate is valid",
	)
	errors.Panic(result.MarkFlagRequired(constant.CommonNameFlag))
	errors.Panic(result.MarkFlagRequired(constant.DomainFlag))

	return result
}
