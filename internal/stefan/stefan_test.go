package stefan

import (
	"math"
	"testing"
)

func iceMaterials() Materials {
	return Materials{Cp: 2090, L: 334000, K: 2.22, Alpha: 1.16e-6}
}

func TestStefanNumberFormula(t *testing.T) {
	ste, err := StefanNumber(iceMaterials(), -10, 0)
	if err != nil {
		t.Fatal(err)
	}
	want := 2090.0 * 10 / 334000
	if math.Abs(ste-want) > 1e-12 {
		t.Fatalf("Ste=%g want=%g", ste, want)
	}
}

func TestLambdaResidual(t *testing.T) {
	result, err := Lambda(0.13)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(result.Residual) > 1e-10 {
		t.Fatalf("residual=%g", result.Residual)
	}
}

func TestSteZeroLambdaZero(t *testing.T) {
	result, err := Lambda(0)
	if err != nil {
		t.Fatal(err)
	}
	if result.Lambda != 0 {
		t.Fatalf("lambda=%g", result.Lambda)
	}
}

func TestFrontSqrtT(t *testing.T) {
	first, err := Evaluate(Input{Materials: iceMaterials(), TWall: -10, TFreeze: 0, T: 3600})
	if err != nil {
		t.Fatal(err)
	}
	fourth, err := Evaluate(Input{Materials: iceMaterials(), TWall: -10, TFreeze: 0, T: 14400})
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(fourth.Position-2*first.Position) > 1e-6 {
		t.Fatalf("%g -> %g", first.Position, fourth.Position)
	}
}

func TestWallTemperatureRejected(t *testing.T) {
	err := ValidateInput(Input{Materials: iceMaterials(), TWall: 0, TFreeze: 0, T: 3600})
	if err == nil {
		t.Fatal("accepted wall at freezing point")
	}
}

func TestTimeInversion(t *testing.T) {
	result, _ := Evaluate(Input{Materials: iceMaterials(), TWall: -10, TFreeze: 0, T: 3600})
	tInv, err := TimeForPosition(result.Lambda, iceMaterials().Alpha, result.Position)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(tInv-3600)/3600 > 1e-9 {
		t.Fatalf("t=%g", tInv)
	}
}

func TestSmallSteApprox(t *testing.T) {
	result, _ := Lambda(0.01)
	approx := SmallSteApprox(0.01)
	if RelativeError(result.Lambda, approx) >= 0.1 {
		t.Fatalf("exact=%g approx=%g", result.Lambda, approx)
	}
}

func TestExampleCentimeters(t *testing.T) {
	scenario, err := LoadScenario("../../example/ice-wall.json")
	if err != nil {
		t.Fatal(err)
	}
	result, err := RunScenario(scenario)
	if err != nil {
		t.Fatal(err)
	}
	if result.Position < 0.01 || result.Position > 0.1 {
		t.Fatalf("s=%g", result.Position)
	}
}

func TestValidationRejects(t *testing.T) {
	m := Materials{Cp: 2090, L: 334000, K: 2.22, Alpha: 0}
	if err := ValidateMaterials(m); err == nil {
		t.Fatal("accepted zero alpha")
	}
}
