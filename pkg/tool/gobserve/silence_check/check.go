package silence_check

import (
	"context"
	"fmt"
	consoleConstant "github.com/funtimecoding/soil/pkg/console/constant"
	monitorConstant "github.com/funtimecoding/soil/pkg/monitor/constant"
	prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gobserve/silence_check/option"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/face"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
)

func Check(
	x context.Context,
	o *option.Silence,
	c face.Client,
	t *terminal.Terminal,
) {
	if o.Set != "" {
		r := client.SilenceRequest{Alert: o.Set}

		if o.Duration > 0 {
			r.Duration = new(o.Duration.String())
		}

		identifier, e := c.PostSilence(x, o.Instance, r)

		if e != nil {
			t.Exitln(e)

			return
		}

		t.Line("Set:", identifier)
	}

	v, e := c.GetSilences(
		x,
		&client.GetSilencesParams{Instance: &o.Instance, Expired: new(true)},
	)

	if e != nil {
		t.Exitln(e)

		return
	}

	if o.Notation {
		printNotation(v.Silences, o, t)

		return
	}

	f := prometheusConstant.AlertmanagerFormat.Copy()

	if o.Copyable {
		f.Tag(consoleConstant.TagCopyable)
	}

	var relevant int

	for _, s := range v.Silences {
		if !o.All && (s.Permanent || s.State != prometheusConstant.ActiveState) {
			continue
		}

		relevant++
		t.Line(line(s, f))

		if s.Matching > 0 {
			t.Line("  Matching:", s.Matching)
		}
	}

	if !o.All && relevant == 0 {
		t.Line(
			fmt.Sprintf(
				"No relevant %s, %d in total",
				monitorConstant.GoSilence.Plural,
				len(v.Silences),
			),
		)
	}
}
