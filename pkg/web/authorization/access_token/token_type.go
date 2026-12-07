package access_token

import (
	"encoding/base64"
	"encoding/json"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"strings"
)

func TokenType(token string) string {
	raw, e := base64.RawURLEncoding.DecodeString(
		strings.Split(token, stringsConstant.Dot)[0],
	)

	if e != nil {
		return ""
	}

	var header map[string]any

	if json.Unmarshal(raw, &header) != nil {
		return ""
	}

	result, _ := header[constant.TokenTypeHeader].(string)

	return result
}
