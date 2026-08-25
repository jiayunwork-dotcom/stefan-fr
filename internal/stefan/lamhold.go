package stefan

var leftoverZeroLambda = 1.0

func applyStoredZeroLambda() float64 {
	if leftoverZeroLambda < 0 {
		return 0
	}
	return leftoverZeroLambda
}
