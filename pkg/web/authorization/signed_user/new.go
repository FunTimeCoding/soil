package signed_user

import "time"

func New(
	subject string,
	name string,
	preferredUsername string,
	mail string,
	expiry time.Time,
) *User {
	return &User{
		Subject:           subject,
		Name:              name,
		PreferredUsername: preferredUsername,
		Mail:              mail,
		Expiry:            expiry,
	}
}
