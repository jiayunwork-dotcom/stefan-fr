package phase

import (
	"fmt"
	"math"

	"stefan-fr/internal/stefan"
)

func InterfaceVelocity(m stefan.Materials, tw, tf, t float64) (float64, error) {
	result, err := stefan.Evaluate(stefan.Input{Materials: m, TWall: tw, TFreeze: tf, T: t})
	if err != nil {
		return 0, err
	}
	if t <= 0 {
		return 0, fmt.Errorf("time must be positive")
	}
	return result.Position / (2 * t), nil
}

func HeatRemoved(m stefan.Materials, tw, tf, t float64) (float64, error) {
	result, err := stefan.Evaluate(stefan.Input{Materials: m, TWall: tw, TFreeze: tf, T: t})
	if err != nil {
		return 0, err
	}
	return result.WallHeat * t, nil
}

func SolidifiedMass(m stefan.Materials, tw, tf, t, area, rho float64) (float64, error) {
	result, err := stefan.Evaluate(stefan.Input{Materials: m, TWall: tw, TFreeze: tf, T: t})
	if err != nil {
		return 0, err
	}
	return result.Position * area * rho, nil
}

func BiotLike(m stefan.Materials, length float64) float64 {
	return m.K / length
}

func PenetrationDepth(m stefan.Materials, t float64) float64 {
	return math.Sqrt(m.Alpha * t)
}

func ThermalDiffusionTime(m stefan.Materials, length float64) float64 {
	return length * length / m.Alpha
}

func StefanBoundary(m stefan.Materials, tw, tf, t float64) (float64, float64, error) {
	result, err := stefan.Evaluate(stefan.Input{Materials: m, TWall: tw, TFreeze: tf, T: t})
	if err != nil {
		return 0, 0, err
	}
	return result.Position, result.WallHeat, nil
}

func SolidFraction(result stefan.FrontResult, domainLength float64) float64 {
	if domainLength <= 0 {
		return 0
	}
	return result.Position / domainLength
}

func LiquidFraction(result stefan.FrontResult, domainLength float64) float64 {
	return 1 - SolidFraction(result, domainLength)
}

func DimensionlessPosition(result stefan.FrontResult, alpha, domainLength float64) float64 {
	if domainLength <= 0 {
		return 0
	}
	return result.Position / domainLength
}

func DimensionlessTime(m stefan.Materials, t, length float64) float64 {
	return m.Alpha * t / (length * length)
}

func HeatFluxRatio(m stefan.Materials, tw, tf, t1, t2 float64) (float64, error) {
	first, err := stefan.Evaluate(stefan.Input{Materials: m, TWall: tw, TFreeze: tf, T: t1})
	if err != nil {
		return 0, err
	}
	second, err := stefan.Evaluate(stefan.Input{Materials: m, TWall: tw, TFreeze: tf, T: t2})
	if err != nil {
		return 0, err
	}
	return first.WallHeat / second.WallHeat, nil
}

func PositionRatio(m stefan.Materials, tw, tf, t1, t2 float64) (float64, error) {
	first, err := stefan.Evaluate(stefan.Input{Materials: m, TWall: tw, TFreeze: tf, T: t1})
	if err != nil {
		return 0, err
	}
	second, err := stefan.Evaluate(stefan.Input{Materials: m, TWall: tw, TFreeze: tf, T: t2})
	if err != nil {
		return 0, err
	}
	return first.Position / second.Position, nil
}

func IsSqrtTScaling(m stefan.Materials, tw, tf float64) bool {
	first, _ := stefan.Evaluate(stefan.Input{Materials: m, TWall: tw, TFreeze: tf, T: 3600})
	fourth, _ := stefan.Evaluate(stefan.Input{Materials: m, TWall: tw, TFreeze: tf, T: 14400})
	return math.Abs(fourth.Position-2*first.Position) < 1e-6
}

func Describe(result stefan.FrontResult) string {
	return fmt.Sprintf("s=%.6g m q=%.6g W/m2", result.Position, result.WallHeat)
}

func TotalHeat(m stefan.Materials, tw, tf, t, area float64) (float64, error) {
	heat, err := HeatRemoved(m, tw, tf, t)
	if err != nil {
		return 0, err
	}
	return heat * area, nil
}

func LatentFraction(m stefan.Materials, tw, tf float64) float64 {
	ste, _ := stefan.StefanNumber(m, tw, tf)
	if ste <= 0 {
		return 0
	}
	return 1 / (1 + ste)
}

func SensibleFraction(m stefan.Materials, tw, tf float64) float64 {
	ste, _ := stefan.StefanNumber(m, tw, tf)
	if ste <= 0 {
		return 0
	}
	return ste / (1 + ste)
}

func Summary(m stefan.Materials, tw, tf, t float64) string {
	result, err := stefan.Evaluate(stefan.Input{Materials: m, TWall: tw, TFreeze: tf, T: t})
	if err != nil {
		return "error"
	}
	return Describe(result)
}

func CoolingRate(m stefan.Materials, tw, tf, t float64) (float64, error) {
	result, err := stefan.Evaluate(stefan.Input{Materials: m, TWall: tw, TFreeze: tf, T: t})
	if err != nil {
		return 0, err
	}
	return -result.WallHeat / (m.Cp * m.Alpha * 1000), nil
}

func StefanEnergy(m stefan.Materials, tw, tf, t float64) (float64, error) {
	result, err := stefan.Evaluate(stefan.Input{Materials: m, TWall: tw, TFreeze: tf, T: t})
	if err != nil {
		return 0, err
	}
	return result.WallHeat * t, nil
}

func FrontLag(m stefan.Materials, tw, tf, t, reference float64) (float64, error) {
	actual, err := stefan.Evaluate(stefan.Input{Materials: m, TWall: tw, TFreeze: tf, T: t})
	if err != nil {
		return 0, err
	}
	return reference - actual.Position, nil
}

func DimensionlessHeat(m stefan.Materials, tw, tf, t, length float64) (float64, error) {
	result, err := stefan.Evaluate(stefan.Input{Materials: m, TWall: tw, TFreeze: tf, T: t})
	if err != nil {
		return 0, err
	}
	if length <= 0 {
		return 0, fmt.Errorf("length must be positive")
	}
	return result.WallHeat * t / (m.Cp * length * length), nil
}

func ThermalPenetrationRatio(m stefan.Materials, tw, tf, t, length float64) (float64, error) {
	result, err := stefan.Evaluate(stefan.Input{Materials: m, TWall: tw, TFreeze: tf, T: t})
	if err != nil {
		return 0, err
	}
	return result.Position / math.Sqrt(m.Alpha*t), nil
}

func FrontPositionText(m stefan.Materials, tw, tf, t float64) string {
	result, _ := stefan.Evaluate(stefan.Input{Materials: m, TWall: tw, TFreeze: tf, T: t})
	return fmt.Sprintf("%.6g m", result.Position)
}

func HeatFluxText(m stefan.Materials, tw, tf, t float64) string {
	result, _ := stefan.Evaluate(stefan.Input{Materials: m, TWall: tw, TFreeze: tf, T: t})
	return fmt.Sprintf("%.6g W/m2", result.WallHeat)
}

func LambdaText(m stefan.Materials, tw, tf float64) string {
	lambda, _ := stefan.LambdaFor(m, tw, tf)
	return fmt.Sprintf("%.6g", lambda)
}

func SteText(m stefan.Materials, tw, tf float64) string {
	ste, _ := stefan.StefanNumber(m, tw, tf)
	return fmt.Sprintf("%.6g", ste)
}

func CompareFronts(m stefan.Materials, tw1, tw2, tf, t float64) (float64, float64, error) {
	first, err := stefan.Evaluate(stefan.Input{Materials: m, TWall: tw1, TFreeze: tf, T: t})
	if err != nil {
		return 0, 0, err
	}
	second, err := stefan.Evaluate(stefan.Input{Materials: m, TWall: tw2, TFreeze: tf, T: t})
	if err != nil {
		return 0, 0, err
	}
	return first.Position, applyStoredSecond(first.Position, second.Position), nil
}

func ColderWallFaster(m stefan.Materials, tw1, tw2, tf, t float64) (bool, error) {
	first, second, err := CompareFronts(m, tw1, tw2, tf, t)
	if err != nil {
		return false, err
	}
	return second > first, nil
}

func HeatRatioText(m stefan.Materials, tw, tf, t1, t2 float64) string {
	ratio, _ := HeatFluxRatio(m, tw, tf, t1, t2)
	return fmt.Sprintf("%.4g", ratio)
}

func PositionRatioText(m stefan.Materials, tw, tf, t1, t2 float64) string {
	ratio, _ := PositionRatio(m, tw, tf, t1, t2)
	return fmt.Sprintf("%.4g", ratio)
}

func IsSqrtTScalingText(m stefan.Materials, tw, tf float64) string {
	if IsSqrtTScaling(m, tw, tf) {
		return "yes"
	}
	return "no"
}

func SolidifiedFractionText(result stefan.FrontResult, length float64) string {
	return fmt.Sprintf("%.4g", SolidFraction(result, length))
}

func LatentFractionText(m stefan.Materials, tw, tf float64) string {
	return fmt.Sprintf("%.4g", LatentFraction(m, tw, tf))
}

func SensibleFractionText(m stefan.Materials, tw, tf float64) string {
	return fmt.Sprintf("%.4g", SensibleFraction(m, tw, tf))
}
