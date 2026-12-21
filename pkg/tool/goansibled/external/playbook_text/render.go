package playbook_text

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/constant"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/external/ansible_event"
	"maps"
	"slices"
	"strings"
)

func Render(events []*ansible_event.Event) string {
	spans := durations(events)
	var lines []string

	for _, e := range events {
		switch e.Kind {
		case constant.EventPlayStart:
			lines = append(
				lines,
				"",
				banner(fmt.Sprintf(constant.ViewPlay, e.Play.Name)),
			)
		case constant.EventTaskStart:
			lines = append(
				lines,
				"",
				banner(header(constant.ViewTask, e.Task, spans)),
			)
		case constant.EventNotifiedTaskStart:
			lines = append(
				lines,
				"",
				banner(header(constant.ViewNotified, e.Task, spans)),
			)
		case constant.EventRunnerOkay,
			constant.EventRunnerFailed,
			constant.EventRunnerSkipped,
			constant.EventRunnerUnreachable:

			for _, host := range slices.Sorted(maps.Keys(e.Hosts)) {
				lines = append(lines, hostLines(e.Kind, host, e.Hosts[host])...)
			}
		case constant.EventStats:
			lines = append(lines, "", banner(constant.ViewRecap))
			lines = append(lines, recap(e.Stats)...)
			lines = append(lines, "")
		}
	}

	return join.Empty(strings.Join(lines, "\n"), "\n")
}
