package value

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	"strings"
)

func quotedText(text string) string {
	quote := "'"

	if strings.Contains(text, "'") && !strings.Contains(text, `"`) {
		quote = `"`
	}

	escaped := strings.NewReplacer(
		`\`,
		`\\`,
		"\n",
		`\n`,
		"\r",
		`\r`,
		"\t",
		`\t`,
		quote,
		join.Empty(`\`, quote),
	).Replace(text)

	return join.Empty(quote, escaped, quote)
}
