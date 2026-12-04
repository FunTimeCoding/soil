package signed_user

import "time"

func (u *User) Expired(now time.Time) bool {
	return !now.Before(u.Expiry)
}
