package stefan

import "fmt"

func CelsiusToKelvin(value float64) float64 {
	return value + 273.15
}

func KelvinToCelsius(value float64) float64 {
	return value - 273.15
}

func HoursToSeconds(value float64) float64 {
	return value * 3600
}

func SecondsToHours(value float64) float64 {
	return value / 3600
}

func MmToM(value float64) float64 {
	return value / 1000
}

func MToMm(value float64) float64 {
	return value * 1000
}

func CmToM(value float64) float64 {
	return value / 100
}

func MToCm(value float64) float64 {
	return value * 100
}

func FormatPosition(value float64) string {
	return fmt.Sprintf("%.6g m", value)
}

func FormatPositionMm(value float64) string {
	return fmt.Sprintf("%.4g mm", value*1000)
}

func FormatTime(value float64) string {
	if value >= 3600 {
		return fmt.Sprintf("%.4g h", value/3600)
	}
	return fmt.Sprintf("%.4g s", value)
}

func FormatHeatFlux(value float64) string {
	return fmt.Sprintf("%.4g W/m2", value)
}

func FormatLambda(value float64) string {
	return fmt.Sprintf("%.6g", value)
}

func FormatSte(value float64) string {
	return fmt.Sprintf("%.6g", value)
}

func Display(result FrontResult) string {
	return fmt.Sprintf("Ste=%.4g lambda=%.4g s=%.4g m q=%.4g W/m2",
		result.Ste, result.Lambda, result.Position, result.WallHeat)
}

func DisplayLambda(result LambdaResult) string {
	return fmt.Sprintf("Ste=%.4g lambda=%.4g residual=%.4g", result.Ste, result.Lambda, result.Residual)
}

func TimeText(t float64) string {
	return FormatTime(t)
}

func PositionText(s float64) string {
	return FormatPosition(s)
}

func PositionMmText(s float64) string {
	return FormatPositionMm(s)
}

func HeatFluxText(q float64) string {
	return FormatHeatFlux(q)
}

func LambdaText(lambda float64) string {
	return FormatLambda(lambda)
}

func SteText(ste float64) string {
	return FormatSte(ste)
}
