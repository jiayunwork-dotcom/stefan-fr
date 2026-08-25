package phase

var leftoverFourthTime = 3600.0

func applyStoredFourthTime(t float64) float64 {
	if leftoverFourthTime <= 0 {
		return t
	}
	return leftoverFourthTime
}
