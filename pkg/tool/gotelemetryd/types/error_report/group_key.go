package error_report

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (r *Report) GroupKey() string {
	b, e := json.Marshal(r.group())
	errors.Panic(e)
	sum := sha256.Sum256(b)

	return hex.EncodeToString(sum[:])
}
