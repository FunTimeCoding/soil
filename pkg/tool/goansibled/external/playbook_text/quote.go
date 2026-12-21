package playbook_text

import (
	"bytes"
	"encoding/json"
	"strings"
)

func quote(s string) string {
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)

	if e.Encode(s) != nil {
		return s
	}

	return strings.TrimSuffix(b.String(), "\n")
}
