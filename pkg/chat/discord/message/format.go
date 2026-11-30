package message

import (
	"github.com/funtimecoding/soil/pkg/console/status"
	"github.com/funtimecoding/soil/pkg/console/status/option"
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/strings/split"
	"github.com/funtimecoding/soil/pkg/text"
	timeConstant "github.com/funtimecoding/soil/pkg/time/constant"
)

func (m *Message) Format(f *option.Format) string {
	lines := split.NewLine(
		text.OptimizeWhitespace(m.Content, soil.CompactWhitespace),
	)
	s := status.New(f).String(
		m.Create.Format(timeConstant.HourMinute),
		m.Author,
		formatLine(f, lines[0]),
	).RawList(m.Raw)

	for _, l := range lines[1:] {
		s.Line("%s", formatLine(f, l))
	}

	return s.Format()
}
