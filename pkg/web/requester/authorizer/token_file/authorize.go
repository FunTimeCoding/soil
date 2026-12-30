package token_file

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/web"
	"net/http"
	"os"
	"strings"
)

func (f *File) Authorize(r *http.Request) error {
	b, e := os.ReadFile(f.path)

	if e != nil {
		return fmt.Errorf("read token: %w", e)
	}

	web.Bearer(r, strings.TrimSpace(string(b)))

	return nil
}
