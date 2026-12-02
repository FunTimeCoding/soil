package backup

import (
	"crypto/sha256"
	"encoding/hex"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"github.com/funtimecoding/soil/pkg/relational/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"io"
	"os"
	"strings"
)

func (s *Store) Verify(path string) error {
	b, e := os.ReadFile(join.Empty(path, constant.ChecksumExtension))

	if e != nil {
		return e
	}

	expect, _, _ := strings.Cut(string(b), " ")
	f, g := os.Open(path)

	if g != nil {
		return g
	}

	defer errors.LogClose(f)
	h := sha256.New()

	if _, i := io.Copy(h, f); i != nil {
		return i
	}

	if actual := hex.EncodeToString(h.Sum(nil)); actual != expect {
		return unexpected.Format(constant.ChecksumMismatch, path)
	}

	return nil
}
