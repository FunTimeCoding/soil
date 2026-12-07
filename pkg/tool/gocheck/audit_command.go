package gocheck

import (
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/goaudit"
	goauditConstant "github.com/funtimecoding/soil/pkg/tool/goaudit/constant"
	goauditOption "github.com/funtimecoding/soil/pkg/tool/goaudit/option"
	"github.com/funtimecoding/soil/pkg/tool/gocheck/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocheck/option"
	"github.com/spf13/cobra"
)

func auditCommand(
	t *terminal.Terminal,
	v *option.Invocation,
) *cobra.Command {
	a := goauditOption.New()
	result := &cobra.Command{
		Use:   constant.AuditCommand,
		Short: "Audit the repository's structure, or print goaudit's tables with --table and --web",
		Args:  cobra.NoArgs,
		Run: func(
			_ *cobra.Command,
			_ []string,
		) {
			root, _ := repository(t, v, nil)
			a.Roots = []string{root}
			a.WorkDirectory = v.WorkDirectory

			if found := goaudit.Run(a); found {
				t.Exit(1)
			}
		},
	}
	f := result.Flags()
	f.BoolVar(
		&a.Table,
		argumentConstant.Table,
		false,
		"Print compliance tables instead of lint-style concerns",
	)
	f.BoolVar(
		&a.Web,
		argumentConstant.Web,
		false,
		"Print what each web frontend uses",
	)
	f.BoolVar(
		&a.Daemon,
		goauditConstant.DaemonFlag,
		false,
		"Report lifecycle daemons without daemon/ (default on where strata/tool/goaudit.yaml sets daemon: true)",
	)

	return result
}
