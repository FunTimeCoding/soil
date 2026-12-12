package silence_check

import (
	"fmt"
	"github.com/docker/go-units"
	consoleConstant "github.com/funtimecoding/soil/pkg/console/constant"
	"github.com/funtimecoding/soil/pkg/console/status"
	"github.com/funtimecoding/soil/pkg/console/status/option"
	prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"
	timeConstant "github.com/funtimecoding/soil/pkg/time/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
	"time"
)

func line(
	s client.Silence,
	f *option.Format,
) string {
	rule := s.Rule

	if rule == prometheusConstant.UnknownRule {
		rule = s.Match
	}

	if f.UseColor {
		rule = consoleConstant.Cyan("%s", rule)
	}

	t := status.New(f).String(rule, s.Author)

	if v, e := time.Parse(time.RFC3339, s.Start); e == nil {
		t.String(fmt.Sprintf("%s ago", units.HumanDuration(time.Since(v))))
	}

	if s.Remaining != nil {
		t.String(fmt.Sprintf("%s remain", *s.Remaining))
	}

	if v, e := time.Parse(time.RFC3339, s.End); e == nil {
		t.String(v.Format(timeConstant.DateMinute))
	}

	if f.HasTag(consoleConstant.TagState) {
		t.String(s.State)
	}

	if s.Link != nil {
		t.DetailLink(*s.Link, "Silence", "")
	}

	if shownComment(s.Comment) {
		comment := s.Comment

		if f.UseColor {
			comment = fmt.Sprintf(
				"Comment: %s",
				consoleConstant.Magenta("%s", comment),
			)
		}

		t.TagLine(consoleConstant.TagComment, "  %s", comment)
	}

	return t.Format()
}
