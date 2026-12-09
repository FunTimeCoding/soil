package signed_user

import "time"

func (u *User) Fresh(
	within time.Duration,
	now time.Time,
) bool {
	return !u.AuthenticatedAt.IsZero() && now.Sub(u.AuthenticatedAt) <= within
}
