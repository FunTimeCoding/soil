package check

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/notation"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/funtimecoding/soil/pkg/system/linux/systemd/jc"
)

func Netstat(x context.Context, verbose bool) []*jc.Output {
	output := Execute(x, systemConstant.NetstatCommand)

	if verbose {
		console.Format("Netstat raw: %s\n", output)
	}

	var result []*jc.Output
	notation.MustDecode(
		Pipe(
			x,
			Pipe(x, output, verbose, systemConstant.Awk, "!seen[$4]++"),
			verbose,
			systemConstant.Jc,
			"--netstat",
			"--monochrome",
		),
		&result,
		true,
	)

	return result
}
