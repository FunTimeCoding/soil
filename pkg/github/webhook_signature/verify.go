package webhook_signature

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"github.com/funtimecoding/soil/pkg/strings/join/key_value"
)

func Verify(
	payload string,
	signature string,
	secret string,
) error {
	if signature == "" {
		return errors.New("signature empty")
	}

	h := hmac.New(sha256.New, []byte(secret))
	h.Write([]byte(payload))
	expected := key_value.Equals("sha256", hex.EncodeToString(h.Sum(nil)))

	if !hmac.Equal([]byte(expected), []byte(signature)) {
		return errors.New("signature mismatch")
	}

	return nil
}
