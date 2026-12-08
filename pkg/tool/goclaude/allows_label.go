package goclaude

import (
	"encoding/json"
	"github.com/funtimecoding/soil/pkg/tool/goclaude/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclaude/settings_file"
	"os"
	"slices"
)

func allowsLabel(path string) bool {
	raw, e := os.ReadFile(path)

	if e != nil {
		return false
	}

	var s settings_file.File

	if f := json.Unmarshal(raw, &s); f != nil {
		return false
	}

	return slices.ContainsFunc(
		s.Permissions.Allow,
		constant.LabelToolAllowance.MatchString,
	)
}
