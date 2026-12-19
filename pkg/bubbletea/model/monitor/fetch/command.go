package fetch

import (
	"charm.land/bubbletea/v2"
	"context"
	"fmt"
	monitorConstant "github.com/funtimecoding/soil/pkg/monitor/constant"
	"strings"
)

func Command(x context.Context, collectors []string) tea.Cmd {
	return func() tea.Msg {
		result := Message{}

		for _, c := range collectors {
			if i := Run(x, c); len(i) > 0 {
				result.Items = append(result.Items, i...)
			}
		}

		alert := fmt.Sprintf("%s-", monitorConstant.GoAlert.Prefix)
		silence := fmt.Sprintf("%s-", monitorConstant.GoSilence.Prefix)
		event := fmt.Sprintf("%s-", monitorConstant.GoKevt.Prefix)
		file := fmt.Sprintf("%s-", monitorConstant.GoFile.Prefix)

		for i, t := range result.Items {
			t.Label = t.Identifier

			for _, prefix := range []string{alert, silence, event, file} {
				if strings.HasPrefix(t.Identifier, prefix) {
					t.Label = fmt.Sprintf("%s%d", prefix, i+1)

					break
				}
			}
		}

		return result
	}
}
