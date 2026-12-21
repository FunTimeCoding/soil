package webhook_signature

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
)

// Reference: https://docs.sentry.io/organization/integrations/integration-platform/webhooks/#verifying-the-signature
func Verify(
	payload string,
	signature string,
	secret string,
) error {
	if secret == "" {
		return errors.New("secret empty")
	}

	if signature == "" {
		return errors.New("signature empty")
	}

	h := hmac.New(sha256.New, []byte(secret))
	h.Write([]byte(payload))

	if !hmac.Equal([]byte(hex.EncodeToString(h.Sum(nil))), []byte(signature)) {
		return errors.New("signature mismatch")
	}

	return nil
}
