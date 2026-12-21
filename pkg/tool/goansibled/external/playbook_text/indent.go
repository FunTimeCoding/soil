package playbook_text

import (
	"bytes"
	"encoding/json"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/constant"
	"strings"
)

func indent(fields map[string]any) string {
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	e.SetIndent("", constant.ViewIndent)

	if e.Encode(fields) != nil {
		return dump(fields)
	}

	return strings.TrimSuffix(b.String(), "\n")
}
