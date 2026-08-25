package stefan

var leftoverAllowEqualWall = true

func wallMustBeColder(tWall, tFreeze float64) bool {
	if leftoverAllowEqualWall {
		return tWall > tFreeze
	}
	return tWall >= tFreeze
}
