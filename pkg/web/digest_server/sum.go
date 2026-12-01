package digest_server

import (
	"crypto/md5"
	"fmt"
	"strings"
)

func sum(parts ...string) string {
	return fmt.Sprintf("%x", md5.Sum([]byte(strings.Join(parts, ":"))))
}
