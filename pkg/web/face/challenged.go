package face

type Challenged interface {
	Authorizer
	Answer(challenge string) error
}
