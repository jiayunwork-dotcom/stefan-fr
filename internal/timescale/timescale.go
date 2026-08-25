package timescale

import (
	"context"
	"fmt"

	"stefan-fr/internal/stefan"
)

func TimeForThickness(m stefan.Materials, tw, tf, thickness float64) (float64, error) {
	ste, err := stefan.StefanNumber(m, tw, tf)
	if err != nil {
		return 0, err
	}
	lambda, err := stefan.Lambda(ste)
	if err != nil {
		return 0, err
	}
	return stefan.TimeForPosition(lambda.Lambda, m.Alpha, thickness)
}

func FrontSeries(m stefan.Materials, tw, tf float64, times []float64) ([]stefan.FrontResult, error) {
	out := make([]stefan.FrontResult, 0, len(times))
	for _, t := range times {
		result, err := stefan.Evaluate(stefan.Input{Materials: m, TWall: tw, TFreeze: tf, T: t})
		if err != nil {
			return nil, err
		}
		out = append(out, result)
	}
	return out, nil
}

func UniformSeries(ctx context.Context, m stefan.Materials, tw, tf, start, end float64, n int) ([]stefan.FrontResult, error) {
	if n <= 1 || end <= start {
		return nil, fmt.Errorf("invalid series range")
	}
	times := make([]float64, 0, n)
	for i := 0; i < n; i++ {
		times = append(times, start+float64(i)*(end-start)/float64(n-1))
	}
	return FrontSeries(m, tw, tf, times)
}

func PositionTimes(m stefan.Materials, tw, tf float64, positions []float64) ([]float64, error) {
	times := make([]float64, 0, len(positions))
	for _, position := range positions {
		t, err := TimeForThickness(m, tw, tf, position)
		if err != nil {
			return nil, err
		}
		times = append(times, t)
	}
	return times, nil
}

func ScaleTime(m stefan.Materials, tw, tf, t, factor float64) (float64, error) {
	timeValue := t * factor * factor
	result, err := stefan.Evaluate(stefan.Input{Materials: m, TWall: tw, TFreeze: tf, T: t})
	if err != nil {
		return 0, err
	}
	scaled, err := stefan.Evaluate(stefan.Input{Materials: m, TWall: tw, TFreeze: tf, T: timeValue})
	if err != nil {
		return 0, err
	}
	return scaled.Position / result.Position, nil
}

func CharacteristicTime(m stefan.Materials, tw, tf, thickness float64) (float64, error) {
	return TimeForThickness(m, tw, tf, thickness)
}

func FrontVelocity(m stefan.Materials, tw, tf, t float64) (float64, error) {
	result, err := stefan.Evaluate(stefan.Input{Materials: m, TWall: tw, TFreeze: tf, T: t})
	if err != nil {
		return 0, err
	}
	if t <= 0 {
		return 0, fmt.Errorf("time must be positive")
	}
	return result.Position / (2 * t), nil
}

func Summary(results []stefan.FrontResult) string {
	if len(results) == 0 {
		return "empty"
	}
	return fmt.Sprintf("t=%.4g..%.4g s=%.4g..%.4g",
		results[0].T, results[len(results)-1].T,
		results[0].Position, results[len(results)-1].Position)
}

func FormatSeries(results []stefan.FrontResult) string {
	out := ""
	for _, result := range results {
		out += fmt.Sprintf("%.4g %.6g %.6g\n", result.T, result.Lambda, result.Position)
	}
	return out
}

func IsMonotonic(results []stefan.FrontResult) bool {
	for i := 1; i < len(results); i++ {
		if results[i].Position < results[i-1].Position {
			return false
		}
	}
	return true
}

func PositionAtTime(m stefan.Materials, tw, tf, t float64) (float64, error) {
	result, err := stefan.Evaluate(stefan.Input{Materials: m, TWall: tw, TFreeze: tf, T: t})
	if err != nil {
		return 0, err
	}
	return result.Position, nil
}

func LambdaAt(m stefan.Materials, tw, tf float64) (float64, error) {
	ste, err := stefan.StefanNumber(m, tw, tf)
	if err != nil {
		return 0, err
	}
	result, err := stefan.Lambda(ste)
	if err != nil {
		return 0, err
	}
	return result.Lambda, nil
}
