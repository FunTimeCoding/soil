package page

import "github.com/funtimecoding/soil/pkg/atlassian/constant"

func Storage(markdown string) string {
	if constant.MacroCommentPattern.MatchString(markdown) {
		return macroMarkup(markdown)
	}

	return Markup(markdown)
}
