package stream_tester

import (
	"bufio"
	"github.com/funtimecoding/soil/pkg/assert"
	"net/http"
	"strings"
)

func (o *Tester) Line(
	r *http.Response,
	prefix string,
) string {
	o.t.Helper()
	found := make(chan string, 1)
	go func() {
		defer close(found)
		s := bufio.NewScanner(r.Body)

		for s.Scan() {
			if strings.HasPrefix(s.Text(), prefix) {
				found <- s.Text()

				return
			}
		}
	}()

	return assert.Signalled(o.t, found)
}
