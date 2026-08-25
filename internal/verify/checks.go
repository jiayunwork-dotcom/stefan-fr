package verify

import (
	"fmt"
	"math"

	"stefan-fr/internal/stefan"
)

type Check struct {
	Name    string `json:"name"`
	OK      bool   `json:"ok"`
	Message string `json:"message"`
}

func CheckResidual() Check {
	result, err := stefan.Lambda(0.13)
	if err != nil {
		return Check{Name: "residual", OK: false, Message: err.Error()}
	}
	ok := math.Abs(result.Residual) < 1e-10
	return Check{Name: "residual", OK: ok, Message: fmt.Sprintf("residual=%.4g", result.Residual)}
}

func CheckSteZero() Check {
	result, err := stefan.Lambda(0)
	if err != nil {
		return Check{Name: "ste-zero", OK: false, Message: err.Error()}
	}
	ok := result.Lambda == 0
	return Check{Name: "ste-zero", OK: ok, Message: fmt.Sprintf("lambda=%g", result.Lambda)}
}

func CheckFrontSqrtT() Check {
	m := stefan.Materials{Cp: 2090, L: 334000, K: 2.22, Alpha: 1.16e-6}
	first, err := stefan.Evaluate(stefan.Input{Materials: m, TWall: -10, TFreeze: 0, T: 3600})
	if err != nil {
		return Check{Name: "front-sqrt-t", OK: false, Message: err.Error()}
	}
	fourth, err := stefan.Evaluate(stefan.Input{Materials: m, TWall: -10, TFreeze: 0, T: 4 * 3600})
	if err != nil {
		return Check{Name: "front-sqrt-t", OK: false, Message: err.Error()}
	}
	ok := math.Abs(fourth.Position-2*first.Position) < 1e-6
	return Check{Name: "front-sqrt-t", OK: ok, Message: fmt.Sprintf("%.6g -> %.6g", first.Position, fourth.Position)}
}

func CheckWallTemperatureRejected() Check {
	m := stefan.Materials{Cp: 2090, L: 334000, K: 2.22, Alpha: 1.16e-6}
	err := stefan.ValidateInput(stefan.Input{Materials: m, TWall: 0, TFreeze: 0, T: 3600})
	ok := err != nil
	return Check{Name: "wall-reject", OK: ok, Message: fmt.Sprintf("err=%v", err)}
}

func CheckSmallSteApprox() Check {
	result, _ := stefan.Lambda(0.01)
	approx := stefan.SmallSteApprox(0.01)
	ok := stefan.RelativeError(result.Lambda, approx) < 0.1
	return Check{Name: "small-ste", OK: ok, Message: fmt.Sprintf("exact=%.6g approx=%.6g", result.Lambda, approx)}
}

func CheckLargerSteLargerLambda() Check {
	small, _ := stefan.Lambda(0.05)
	large, _ := stefan.Lambda(0.5)
	ok := large.Lambda > small.Lambda
	return Check{Name: "ste-order", OK: ok, Message: fmt.Sprintf("%.6g -> %.6g", small.Lambda, large.Lambda)}
}

func CheckTimeInversion() Check {
	m := stefan.Materials{Cp: 2090, L: 334000, K: 2.22, Alpha: 1.16e-6}
	result, err := stefan.Evaluate(stefan.Input{Materials: m, TWall: -10, TFreeze: 0, T: 3600})
	if err != nil {
		return Check{Name: "time-inversion", OK: false, Message: err.Error()}
	}
	lambda, _ := stefan.Lambda(result.Ste)
	t, err := stefan.TimeForPosition(lambda.Lambda, m.Alpha, result.Position)
	if err != nil {
		return Check{Name: "time-inversion", OK: false, Message: err.Error()}
	}
	ok := math.Abs(t-3600)/3600 < 1e-9
	return Check{Name: "time-inversion", OK: ok, Message: fmt.Sprintf("t=%.6g", t)}
}

func CheckIceExampleCentimeters() Check {
	scenario, err := stefan.LoadScenario("../../example/ice-wall.json")
	if err != nil {
		return Check{Name: "ice-example", OK: false, Message: err.Error()}
	}
	result, err := stefan.RunScenario(scenario)
	if err != nil {
		return Check{Name: "ice-example", OK: false, Message: err.Error()}
	}
	ok := result.Position > 0.01 && result.Position < 0.1
	return Check{Name: "ice-example", OK: ok, Message: fmt.Sprintf("s=%.6g m", result.Position)}
}

func RunAll() []Check {
	return []Check{
		CheckResidual(),
		CheckSteZero(),
		CheckFrontSqrtT(),
		CheckWallTemperatureRejected(),
		CheckSmallSteApprox(),
		CheckLargerSteLargerLambda(),
		CheckTimeInversion(),
		CheckIceExampleCentimeters(),
	}
}

func AllPass(checks []Check) bool {
	for _, check := range checks {
		if !check.OK {
			return false
		}
	}
	return true
}

func FormatChecks(checks []Check) string {
	out := ""
	for _, check := range checks {
		state := "PASS"
		if !check.OK {
			state = "FAIL"
		}
		out += fmt.Sprintf("%-20s %s %s\n", check.Name, state, check.Message)
	}
	return out
}

func CheckValidationRejects() Check {
	err := stefan.ValidateInput(stefan.Input{
		Materials: stefan.Materials{Cp: 2090, L: 334000, K: 2.22, Alpha: 0},
		TWall:     -10, TFreeze: 0, T: 3600,
	})
	ok := err != nil
	return Check{Name: "validation", OK: ok, Message: fmt.Sprintf("err=%v", err)}
}

func CheckHeatFluxFinite() Check {
	m := stefan.Materials{Cp: 2090, L: 334000, K: 2.22, Alpha: 1.16e-6}
	result, _ := stefan.Evaluate(stefan.Input{Materials: m, TWall: -10, TFreeze: 0, T: 3600})
	ok := !math.IsNaN(result.WallHeat) && result.WallHeat > 0
	return Check{Name: "heat-flux", OK: ok, Message: fmt.Sprintf("q=%.4g", result.WallHeat)}
}

func CheckSteFormula() Check {
	m := stefan.Materials{Cp: 2090, L: 334000, K: 2.22, Alpha: 1.16e-6}
	ste, err := stefan.StefanNumber(m, -10, 0)
	if err != nil {
		return Check{Name: "ste-formula", OK: false, Message: err.Error()}
	}
	want := 2090.0 * 10 / 334000
	ok := math.Abs(ste-want) < 1e-12
	return Check{Name: "ste-formula", OK: ok, Message: fmt.Sprintf("Ste=%.12f want=%.12f", ste, want)}
}

func CheckLambdaPositive() Check {
	result, _ := stefan.Lambda(0.13)
	ok := result.Lambda > 0
	return Check{Name: "lambda-positive", OK: ok, Message: fmt.Sprintf("lambda=%.6g", result.Lambda)}
}

func CheckPositionZeroAtZeroTime() Check {
	m := stefan.Materials{Cp: 2090, L: 334000, K: 2.22, Alpha: 1.16e-6}
	result, _ := stefan.Evaluate(stefan.Input{Materials: m, TWall: -10, TFreeze: 0, T: 0})
	ok := result.Position == 0
	return Check{Name: "zero-time", OK: ok, Message: fmt.Sprintf("s=%g", result.Position)}
}
