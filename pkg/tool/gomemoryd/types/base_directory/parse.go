package base_directory

import (
	"github.com/funtimecoding/soil/pkg/strings/split"
	"strings"
)

func Parse(value string) List {
	var result List

	for _, entry := range split.Comma(value) {
		if entry = strings.TrimSpace(entry); entry != "" {
			result = append(result, entry)
		}
	}

	return result
}
