package base

import (
	"github.com/funtimecoding/soil/pkg/console/prompt"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/terminal/terminal_tester"
	"github.com/funtimecoding/soil/pkg/tool/gocertificate"
	"github.com/funtimecoding/soil/pkg/tool/gocertificate/unit/closing_reader"
	"github.com/spf13/cobra"
	"io"
	"strings"
	"time"
)

func (o *Tester) Run(
	input string,
	arguments ...string,
) (string, string, int) {
	o.t.Helper()

	return terminal_tester.NewRunner(o.t).Run(
		func(m *terminal.Terminal) *cobra.Command {
			return gocertificate.New(
				o.Client,
				m,
				strings.NewReader(input),
				o.Key,
				func() (*prompt.Prompt, error) {
					return prompt.New(
						closing_reader.New(
							strings.NewReader(o.Answer),
							func() { o.Early = o.Early || !o.Key.Closed },
						),
						o.Asked,
						io.NopCloser(nil),
					), nil
				},
				func() time.Time { return o.Now },
			)
		},
		arguments...,
	)
}
