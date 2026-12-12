package load_failure

import "time"

func New(
	packagePath string,
	cause error,
	touched time.Time,
) *LoadFailureError {
	return &LoadFailureError{
		Package: packagePath,
		Cause:   cause,
		Touched: touched,
	}
}
