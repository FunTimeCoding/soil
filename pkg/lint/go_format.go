package lint

import (
	"bytes"
	"github.com/funtimecoding/soil/pkg/lint/constant"
	"github.com/funtimecoding/soil/pkg/lint/file_report"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"go/format"
	"io"
	"strings"
)

func GoFormat(
	path string,
	r io.Reader,
) *file_report.Report {
	content, e := io.ReadAll(r)
	s := file_report.New(path, bytes.NewReader(content))
	var lines []string

	for s.Scan() {
		line, _ := s.Text()
		lines = append(lines, line)
	}

	formatted, f := format.Source(content)

	if e != nil || f != nil || bytes.Equal(formatted, content) {
		for _, line := range lines {
			s.PassLine(line)
		}

		return s.Finalize()
	}

	fixed := strings.Split(
		strings.TrimSuffix(string(formatted), stringsConstant.Unix),
		stringsConstant.Unix,
	)
	first := firstDifference(lines, fixed)
	s.AddConcern(
		constant.GoFormatKey,
		constant.GoFormatText,
		path,
		first+1,
		lineOrEmpty(lines, first),
		true,
	)

	for _, line := range fixed {
		s.ChangedLine(line)
	}

	return s.Finalize()
}
