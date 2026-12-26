package file_edit

import "github.com/funtimecoding/soil/pkg/text/literal_edit/match"

type Edit struct {
	Path    string
	Input   string
	content string
	matches []*match.Match
}
