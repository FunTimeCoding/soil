package digest

import "github.com/funtimecoding/soil/pkg/web/constant"

func (d *Digest) Answer(challenge string) error {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	d.realm = challengeField(challenge, constant.DigestRealm)
	d.nonce = challengeField(challenge, constant.DigestNonce)
	d.opaque = challengeField(challenge, constant.DigestOpaque)
	d.count = 0

	return nil
}
