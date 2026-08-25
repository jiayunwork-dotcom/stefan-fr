package cli

import (
	"testing"

	"stefan-fr/internal/stefan"
)

func TestValidateInput(t *testing.T) {
	if err := validateInput(2090, 334000, 2.22, 1.16e-6, -10, 0, 3600); err != nil {
		t.Fatal(err)
	}
	if err := validateInput(2090, 334000, 2.22, 1.16e-6, 0, 0, 3600); err == nil {
		t.Fatal("accepted wall at freezing")
	}
}

func TestValidateLambda(t *testing.T) {
	if err := validateLambda(0.13); err != nil {
		t.Fatal(err)
	}
	if err := validateLambda(-1); err == nil {
		t.Fatal("accepted negative Ste")
	}
}

func TestLoadExample(t *testing.T) {
	scenario, err := loadExample("../../example/ice-wall.json")
	if err != nil {
		t.Fatal(err)
	}
	if scenario.Input.T != 3600 {
		t.Fatalf("scenario=%+v", scenario)
	}
}

func TestExamplePaths(t *testing.T) {
	if len(ExamplePaths()) != 1 {
		t.Fatal("expected one example path")
	}
}

func TestEvaluateExample(t *testing.T) {
	scenario, _ := loadExample("../../example/ice-wall.json")
	result, err := stefan.RunScenario(scenario)
	if err != nil {
		t.Fatal(err)
	}
	if result.Position < 0.01 || result.Position > 0.1 {
		t.Fatalf("s=%g", result.Position)
	}
}
