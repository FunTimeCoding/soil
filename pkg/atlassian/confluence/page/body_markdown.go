package page

import (
	"github.com/funtimecoding/soil/pkg/atlassian/confluence/basic/response"
	"github.com/funtimecoding/soil/pkg/text"
	"github.com/funtimecoding/soil/pkg/text/option"
)

func bodyMarkdown(b response.Body) string {
	if b.Storage.Value == "" {
		return ""
	}

	result := Markdown(b.Storage.Value)
	p := option.New()
	p.AllowedBlankLines = 0
	p.TrailingNewline = false
	result = text.OptimizeWhitespace(result, p)

	return result
}
