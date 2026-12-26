package guard

import (
	"github.com/funtimecoding/soil/pkg/tool/goclaude/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclaude/guard/shell_script"
	"strings"
)

func perlEditCall(c *shell_script.Call) bool {
	if c.Name != constant.PerlCommand {
		return false
	}

	value := false

	for _, argument := range c.Words[1:] {
		flag := argument.Lit()

		if value {
			value = false

			continue
		}

		if flag == constant.OptionTerminator || !strings.HasPrefix(flag, "-") {
			return false
		}

		for i, r := range flag[1:] {
			if r == constant.PerlEditFlag {
				return true
			}

			if strings.ContainsRune(constant.PerlArgumentFlags, r) {
				value = i == len(flag)-2

				break
			}
		}
	}

	return false
}
