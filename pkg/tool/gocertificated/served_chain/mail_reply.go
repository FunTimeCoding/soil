package served_chain

import (
	"bufio"
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"strings"
)

func mailReply(
	r *bufio.Reader,
	code string,
) ([]string, error) {
	var result []string

	for {
		line, e := r.ReadString('\n')

		if e != nil {
			return nil, e
		}

		line = strings.TrimRight(line, "\r\n")

		if len(line) < 4 || !strings.HasPrefix(line, code) {
			return nil, fmt.Errorf(constant.MailRefused, line, code)
		}

		result = append(result, line)

		if line[3] == ' ' {
			return result, nil
		}
	}
}
