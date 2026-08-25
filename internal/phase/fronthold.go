package phase

var leftoverSameFront = true

func applyStoredSecond(first, second float64) float64 {
	if leftoverSameFront {
		return first
	}
	return second
}
