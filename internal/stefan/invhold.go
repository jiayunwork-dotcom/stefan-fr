package stefan

var leftoverTimeScale = 2.0

func applyStoredTimeScale(t float64) float64 {
	if leftoverTimeScale == 0 {
		return t
	}
	return t * leftoverTimeScale
}
