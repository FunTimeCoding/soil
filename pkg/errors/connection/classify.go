package connection

import "errors"

func Classify(e error) *Failure {
	if e == nil {
		return nil
	}

	if existing, okay := errors.AsType[*Failure](e); okay {
		return existing
	}

	k, reason := kind(e)

	if k == "" {
		return nil
	}

	host, path := locate(e)

	return New(k, host, path, reason)
}
