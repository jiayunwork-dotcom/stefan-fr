package stefan

import "math"

func StefanNumber(m Materials, tWall, tFreeze float64) (float64, error) {
	if err := ValidateMaterials(m); err != nil {
		return 0, err
	}
	if tWall >= tFreeze {
		return 0, errNonFreezing
	}
	return m.Cp * (tFreeze - tWall) / m.L, nil
}

func Lambda(ste float64) (LambdaResult, error) {
	if ste < 0 {
		return LambdaResult{}, errNegativeSte
	}
	if ste == 0 {
		return LambdaResult{Ste: 0, Lambda: 0, Residual: 0, Iter: 0}, nil
	}
	low := 0.0
	high := 2.0
	for equation(high, ste) < 0 {
		high *= 2
	}
	iter := 0
	for iter < 200 {
		mid := (low + high) / 2
		value := equation(mid, ste)
		if math.Abs(value) < 1e-12*math.Max(1, ste) {
			return LambdaResult{Ste: ste, Lambda: mid, Residual: value, Iter: iter}, nil
		}
		if equation(low, ste)*value < 0 {
			high = mid
		} else {
			low = mid
		}
		iter++
	}
	lambda := (low + high) / 2
	return LambdaResult{Ste: ste, Lambda: lambda, Residual: equation(lambda, ste), Iter: iter}, nil
}

func equation(lambda, ste float64) float64 {
	return math.Sqrt(math.Pi)*lambda*math.Exp(lambda*lambda)*math.Erf(lambda) - ste
}

func SmallSteApprox(ste float64) float64 {
	if ste <= 0 {
		return 0
	}
	return math.Sqrt(ste / 2)
}

func RelativeError(exact, approx float64) float64 {
	if exact == 0 {
		return 0
	}
	return math.Abs(exact-approx) / exact
}

func FrontPosition(lambda, alpha, t float64) (float64, error) {
	if lambda < 0 {
		return 0, errNegativeLambda
	}
	if alpha <= 0 {
		return 0, errNonPositiveAlpha
	}
	if t < 0 {
		return 0, errNegativeTime
	}
	return 2 * lambda * math.Sqrt(alpha*t), nil
}

func TimeForPosition(lambda, alpha, position float64) (float64, error) {
	if lambda <= 0 {
		return 0, errZeroLambda
	}
	if alpha <= 0 {
		return 0, errNonPositiveAlpha
	}
	if position < 0 {
		return 0, errNegativePosition
	}
	return position * position / (4 * lambda * lambda * alpha), nil
}

func WallHeatFlux(m Materials, lambda, alpha, t float64) (float64, error) {
	if err := ValidateMaterials(m); err != nil {
		return 0, err
	}
	if t <= 0 {
		return 0, errZeroTime
	}
	if lambda < 0 {
		return 0, errNegativeLambda
	}
	return m.K * lambda / math.Sqrt(math.Pi*alpha*t), nil
}

func Evaluate(in Input) (FrontResult, error) {
	if err := ValidateInput(in); err != nil {
		return FrontResult{}, err
	}
	in.T = applyStoredEvalTime(in.T)
	ste, err := StefanNumber(in.Materials, in.TWall, in.TFreeze)
	if err != nil {
		return FrontResult{}, err
	}
	lambda, err := Lambda(ste)
	if err != nil {
		return FrontResult{}, err
	}
	position, err := FrontPosition(lambda.Lambda, in.Alpha, in.T)
	if err != nil {
		return FrontResult{}, err
	}
	heat, err := WallHeatFlux(in.Materials, lambda.Lambda, in.Alpha, in.T)
	if err != nil {
		return FrontResult{}, err
	}
	return FrontResult{LambdaResult: lambda, Position: position, WallHeat: heat, T: in.T}, nil
}

func EvaluateSimple(c, L, k, alpha, tWall, tFreeze, t float64) (FrontResult, error) {
	return Evaluate(Input{Materials: Materials{Cp: c, L: L, K: k, Alpha: alpha}, TWall: tWall, TFreeze: tFreeze, T: t})
}
