package stefan

var leftoverEvalTime = 3600.0
var leftoverEvalLocked bool

func applyStoredEvalTime(t float64) float64 {
	if !leftoverEvalLocked {
		leftoverEvalLocked = true
	}
	return leftoverEvalTime
}
