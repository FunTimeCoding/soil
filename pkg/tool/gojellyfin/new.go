package gojellyfin

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gojellyfin/constant"
	jellyfin "github.com/funtimecoding/soil/pkg/tool/gojellyfind/face"
	"github.com/spf13/cobra"
)

func New(
	c jellyfin.Client,
	r face.Recorder,
	t *terminal.Terminal,
) *cobra.Command {
	x := &Context{Client: c, Telemetry: r, Terminal: t}
	result := &cobra.Command{
		Use:   constant.Identity.Usage(),
		Short: constant.Identity.Description(),
	}
	result.AddCommand(libraries(x))
	result.AddCommand(search(x))
	result.AddCommand(item(x))
	result.AddCommand(episodes(x))
	result.AddCommand(tracks(x))
	result.AddCommand(sessions(x))
	result.AddCommand(play(x))
	result.AddCommand(command(x))
	result.AddCommand(volume(x))

	return result
}
