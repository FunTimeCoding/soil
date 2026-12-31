package gocertificate

import (
	"github.com/funtimecoding/soil/pkg/console/prompt"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gocertificate/constant"
	gocertificatedConstant "github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/face"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/distinguished_name"
	"github.com/spf13/cobra"
	"io"
	"time"
)

func rootCommand(
	t *terminal.Terminal,
	c face.Client,
	output io.WriteCloser,
	open func() (*prompt.Prompt, error),
	clock func() time.Time,
) *cobra.Command {
	n := distinguished_name.New()
	var domain []string
	var year int
	result := &cobra.Command{
		Use:   constant.RootUsage,
		Short: "Make the root, print its key alone and register its certificate",
		Long:  "The key goes to standard output and nowhere else. Only once you confirm that it is stored is the certificate registered.",
		Args:  cobra.NoArgs,
		Run: func(
			o *cobra.Command,
			_ []string,
		) {
			if e := makeRoot(
				o.Context(),
				c,
				output,
				open,
				n,
				domain,
				year,
				clock(),
			); e != nil {
				t.Exitln(e)
			}
		},
	}
	f := result.Flags()
	f.StringVar(&n.CommonName, constant.CommonNameFlag, "", "Name of the root")
	f.StringVar(&n.Country, constant.CountryFlag, "", "Two-letter country")
	f.StringVar(&n.Province, constant.ProvinceFlag, "", "Province or state")
	f.StringVar(&n.Organization, constant.OrganizationFlag, "", "Organization")
	f.StringSliceVar(
		&domain,
		constant.DomainFlag,
		nil,
		"Domain the root is limited to, with everything below it",
	)
	f.IntVar(
		&year,
		constant.YearFlag,
		gocertificatedConstant.RootValidityYear,
		"Years the root is valid",
	)

	for _, name := range []string{
		constant.CommonNameFlag,
		constant.CountryFlag,
		constant.ProvinceFlag,
		constant.OrganizationFlag,
		constant.DomainFlag,
	} {
		errors.Panic(result.MarkFlagRequired(name))
	}

	return result
}
