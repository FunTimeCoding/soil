package identity_server

import (
	"crypto/sha256"
	"encoding/base64"
	"github.com/funtimecoding/soil/pkg/strings/join"
)

func pairwise(
	client string,
	object string,
) string {
	h := sha256.Sum256([]byte(join.Colon(client, object)))

	return base64.RawURLEncoding.EncodeToString(h[:])
}
