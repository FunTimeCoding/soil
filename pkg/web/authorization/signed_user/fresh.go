package signed_user

import "time"

func (u *User) Fresh(
	within time.Duration,
	now time.Time,
) bool {
	return !u.AuthenticationTime.IsZero() && now.Sub(u.AuthenticationTime) <= within
}
