package webhook_signature

import (
	"crypto/hmac"
	"crypto/sha512"
	"encoding/hex"
	"errors"
)

func Verify(
	payload string,
	signature string,
	secret string,
) error {
	if signature == "" {
		return errors.New("signature empty")
	}

	h := hmac.New(sha512.New, []byte(secret))
	h.Write([]byte(payload))
	expected := hex.EncodeToString(h.Sum(nil))

	if !hmac.Equal([]byte(expected), []byte(signature)) {
		return errors.New("signature mismatch")
	}

	return nil
}
