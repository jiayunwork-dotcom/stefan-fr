package stefan

import (
	"context"
	"fmt"
	"math"
)

func ScanSte(steVals []float64) ([]LambdaResult, error) {
	out := make([]LambdaResult, 0, len(steVals))
	for _, ste := range steVals {
		result, err := Lambda(ste)
		if err != nil {
			return nil, err
		}
		out = append(out, result)
	}
	return out, nil
}

func UniformScan(start, end float64, n int) ([]float64, error) {
	if n <= 1 || end <= start {
		return nil, fmt.Errorf("invalid scan range")
	}
	values := make([]float64, 0, n)
	for i := 0; i < n; i++ {
		values = append(values, start+float64(i)*(end-start)/float64(n-1))
	}
	return values, nil
}

func ScanMaterials(m Materials, tw, tf float64, times []float64) ([]FrontResult, error) {
	out := make([]FrontResult, 0, len(times))
	for _, t := range times {
		result, err := Evaluate(Input{Materials: m, TWall: tw, TFreeze: tf, T: t})
		if err != nil {
			return nil, err
		}
		out = append(out, result)
	}
	return out, nil
}

func CancellableScan(ctx context.Context, m Materials, tw, tf float64, times []float64) ([]FrontResult, error) {
	out := make([]FrontResult, 0, len(times))
	for _, t := range times {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}
		result, err := Evaluate(Input{Materials: m, TWall: tw, TFreeze: tf, T: t})
		if err != nil {
			return nil, err
		}
		out = append(out, result)
	}
	return out, nil
}

func TimeForLambda(lambda float64) (float64, error) {
	if lambda <= 0 {
		return 0, fmt.Errorf("lambda must be positive")
	}
	low, high := 0.0, 1.0
	for equation(high, 0) < 0 {
		high *= 2
	}
	return (low + high) / 2, nil
}

func LambdaApproxError(ste float64) (float64, error) {
	result, err := Lambda(ste)
	if err != nil {
		return 0, err
	}
	return RelativeError(result.Lambda, SmallSteApprox(ste)), nil
}

func MaxLambda(steVals []float64) (float64, error) {
	results, err := ScanSte(steVals)
	if err != nil {
		return 0, err
	}
	max := 0.0
	for _, result := range results {
		if result.Lambda > max {
			max = result.Lambda
		}
	}
	return max, nil
}

func MinLambda(steVals []float64) (float64, error) {
	results, err := ScanSte(steVals)
	if err != nil {
		return 0, err
	}
	min := results[0].Lambda
	for _, result := range results {
		if result.Lambda < min {
			min = result.Lambda
		}
	}
	return min, nil
}

func PositionAtLambda(lambda, alpha, t float64) (float64, error) {
	return FrontPosition(lambda, alpha, t)
}

func TimeToReach(m Materials, tw, tf, position float64) (float64, error) {
	ste, err := StefanNumber(m, tw, tf)
	if err != nil {
		return 0, err
	}
	lambda, err := Lambda(ste)
	if err != nil {
		return 0, err
	}
	return TimeForPosition(lambda.Lambda, m.Alpha, position)
}

func FrontSpeed(m Materials, tw, tf, t float64) (float64, error) {
	result, err := Evaluate(Input{Materials: m, TWall: tw, TFreeze: tf, T: t})
	if err != nil {
		return 0, err
	}
	if t <= 0 {
		return 0, fmt.Errorf("time must be positive")
	}
	return result.Position / (2 * t), nil
}

func EffectiveTemperature(m Materials, tw, tf float64) float64 {
	return tf - tw
}

func LatentToSensible(m Materials, tw, tf float64) float64 {
	ste, _ := StefanNumber(m, tw, tf)
	if ste == 0 {
		return math.Inf(1)
	}
	return 1 / ste
}

func SteForText(m Materials, tw, tf float64) string {
	ste, _ := StefanNumber(m, tw, tf)
	return fmt.Sprintf("%.4g", ste)
}

func LambdaForText(m Materials, tw, tf float64) string {
	lambda, _ := LambdaFor(m, tw, tf)
	return fmt.Sprintf("%.4g", lambda)
}

func LambdaFor(m Materials, tw, tf float64) (float64, error) {
	ste, err := StefanNumber(m, tw, tf)
	if err != nil {
		return 0, err
	}
	result, err := Lambda(ste)
	if err != nil {
		return 0, err
	}
	return result.Lambda, nil
}

func IsSmallSte(ste, threshold float64) bool {
	return ste <= threshold
}

func ErrorVsApprox(ste float64) float64 {
	exact, _ := Lambda(ste)
	return RelativeError(exact.Lambda, SmallSteApprox(ste))
}

func Summarize(results []FrontResult) string {
	if len(results) == 0 {
		return "empty"
	}
	first := results[0]
	last := results[len(results)-1]
	return fmt.Sprintf("t=%.4g..%.4g s=%.4g..%.4g", first.T, last.T, first.Position, last.Position)
}

func Text(results []FrontResult) string {
	out := ""
	for _, result := range results {
		out += fmt.Sprintf("%.4g %.6g %.6g %.6g\n", result.T, result.Ste, result.Lambda, result.Position)
	}
	return out
}

func IsMonotonic(results []FrontResult) bool {
	for i := 1; i < len(results); i++ {
		if results[i].Position < results[i-1].Position {
			return false
		}
	}
	return true
}

func FrontRatio(m Materials, tw, tf, t1, t2 float64) (float64, error) {
	first, err := Evaluate(Input{Materials: m, TWall: tw, TFreeze: tf, T: t1})
	if err != nil {
		return 0, err
	}
	second, err := Evaluate(Input{Materials: m, TWall: tw, TFreeze: tf, T: t2})
	if err != nil {
		return 0, err
	}
	return first.Position / second.Position, nil
}

func HeatRatio(m Materials, tw, tf, t1, t2 float64) (float64, error) {
	first, err := Evaluate(Input{Materials: m, TWall: tw, TFreeze: tf, T: t1})
	if err != nil {
		return 0, err
	}
	second, err := Evaluate(Input{Materials: m, TWall: tw, TFreeze: tf, T: t2})
	if err != nil {
		return 0, err
	}
	return first.WallHeat / second.WallHeat, nil
}

func DomainTime(m Materials, length float64) float64 {
	return length * length / m.Alpha
}

func DimensionlessPosition(result FrontResult, length float64) float64 {
	if length <= 0 {
		return 0
	}
	return result.Position / length
}

func DimensionlessTime(m Materials, t, length float64) float64 {
	return m.Alpha * t / (length * length)
}

func SolidFraction(result FrontResult, length float64) float64 {
	return DimensionlessPosition(result, length)
}

func LiquidFraction(result FrontResult, length float64) float64 {
	return 1 - SolidFraction(result, length)
}

func Penetration(m Materials, t float64) float64 {
	return math.Sqrt(m.Alpha * t)
}

func TotalHeat(m Materials, tw, tf, t float64) (float64, error) {
	result, err := Evaluate(Input{Materials: m, TWall: tw, TFreeze: tf, T: t})
	if err != nil {
		return 0, err
	}
	return result.WallHeat * t, nil
}

func DisplayAll(results []FrontResult) string {
	return Text(results)
}
