package credential

import "time"

func (c *Credential) Expired(now time.Time) bool {
	return !c.ExpireTime.After(now)
}
