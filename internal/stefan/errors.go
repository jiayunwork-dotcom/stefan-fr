package stefan

import "errors"

var (
	errNonFreezing      = errors.New("wall temperature must be below freezing point")
	errNegativeSte      = errors.New("Stefan number must be non-negative")
	errNegativeLambda   = errors.New("lambda must be non-negative")
	errNonPositiveAlpha = errors.New("alpha must be positive")
	errNegativeTime     = errors.New("time must be non-negative")
	errZeroLambda       = errors.New("lambda must be positive to invert time")
	errNegativePosition = errors.New("position must be non-negative")
	errZeroTime         = errors.New("time must be positive for heat flux")
)

func IsStefanError(err error) bool {
	return errors.Is(err, errNonFreezing) || errors.Is(err, errNegativeSte) ||
		errors.Is(err, errNonPositiveAlpha) || errors.Is(err, errNegativeTime) ||
		errors.Is(err, errZeroLambda) || errors.Is(err, errNegativePosition) ||
		errors.Is(err, errZeroTime)
}
