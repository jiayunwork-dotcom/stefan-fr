package phase

import (
	"testing"

	"stefan-fr/internal/stefan"
)

func materials() stefan.Materials {
	return stefan.Materials{Cp: 2090, L: 334000, K: 2.22, Alpha: 1.16e-6}
}

func TestInterfaceVelocity(t *testing.T) {
	value, err := InterfaceVelocity(materials(), -10, 0, 3600)
	if err != nil {
		t.Fatal(err)
	}
	if value <= 0 {
		t.Fatalf("v=%g", value)
	}
}

func TestHeatRemoved(t *testing.T) {
	value, err := HeatRemoved(materials(), -10, 0, 3600)
	if err != nil {
		t.Fatal(err)
	}
	if value <= 0 {
		t.Fatalf("heat=%g", value)
	}
}

func TestSqrtTScaling(t *testing.T) {
	if !IsSqrtTScaling(materials(), -10, 0) {
		t.Fatal("not sqrt t scaling")
	}
}

func TestLatentFraction(t *testing.T) {
	if LatentFraction(materials(), -10, 0) <= 0 {
		t.Fatal("latent fraction invalid")
	}
}

func TestCompareFronts(t *testing.T) {
	first, second, err := CompareFronts(materials(), -10, -20, 0, 3600)
	if err != nil {
		t.Fatal(err)
	}
	if second <= first {
		t.Fatalf("%g -> %g", first, second)
	}
}

func TestSolidFraction(t *testing.T) {
	result, _ := stefan.Evaluate(stefan.Input{Materials: materials(), TWall: -10, TFreeze: 0, T: 3600})
	if SolidFraction(result, 0.1) <= 0 {
		t.Fatal("solid fraction invalid")
	}
}

func TestSummary(t *testing.T) {
	if Summary(materials(), -10, 0, 3600) == "" {
		t.Fatal("empty summary")
	}
}
