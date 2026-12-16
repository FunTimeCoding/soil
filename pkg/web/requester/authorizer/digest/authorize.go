package digest

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
)

func (d *Digest) Authorize(r *http.Request) error {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	if d.nonce == "" {
		return nil
	}

	seed := make([]byte, constant.DigestClientNonceLength)

	if _, e := rand.Read(seed); e != nil {
		return e
	}

	d.count++
	client := hex.EncodeToString(seed)
	count := fmt.Sprintf(constant.DigestCountFormat, d.count)
	path := r.URL.RequestURI()
	header := fmt.Sprintf(
		constant.DigestAuthorizationFormat,
		d.user,
		d.realm,
		d.nonce,
		path,
		constant.DigestProtection,
		count,
		client,
		hexDigest(
			hexDigest(d.user, d.realm, d.password),
			d.nonce,
			count,
			client,
			constant.DigestProtection,
			hexDigest(r.Method, path),
		),
		constant.DigestAlgorithm,
	)

	if d.opaque != "" {
		header = fmt.Sprintf(constant.DigestOpaqueFormat, header, d.opaque)
	}

	r.Header.Set(constant.AuthorizationHeader, header)

	return nil
}
