package issuer

func New(
	identifier string,
	key string,
	certificate string,
) *Issuer {
	return &Issuer{Identifier: identifier, Key: key, Certificate: certificate}
}
