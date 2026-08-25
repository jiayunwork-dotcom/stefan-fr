package timescale

import (
	"context"
	"testing"

	"stefan-fr/internal/stefan"
)

func materials() stefan.Materials {
	return stefan.Materials{Cp: 2090, L: 334000, K: 2.22, Alpha: 1.16e-6}
}

func TestTimeForThickness(t *testing.T) {
	tInv, err := TimeForThickness(materials(), -10, 0, 0.05)
	if err != nil {
		t.Fatal(err)
	}
	if tInv <= 0 {
		t.Fatalf("t=%g", tInv)
	}
}

func TestFrontSeries(t *testing.T) {
	results, err := FrontSeries(materials(), -10, 0, []float64{60, 3600})
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 2 {
		t.Fatalf("len=%d", len(results))
	}
}

func TestUniformSeries(t *testing.T) {
	results, err := UniformSeries(context.Background(), materials(), -10, 0, 60, 3600, 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 5 {
		t.Fatalf("len=%d", len(results))
	}
}

func TestIsMonotonic(t *testing.T) {
	results, _ := FrontSeries(materials(), -10, 0, []float64{60, 120, 3600})
	if !IsMonotonic(results) {
		t.Fatal("series not monotonic")
	}
}

func TestSummaryAndFormat(t *testing.T) {
	results, _ := FrontSeries(materials(), -10, 0, []float64{60, 3600})
	if Summary(results) == "" || FormatSeries(results) == "" {
		t.Fatal("empty output")
	}
}

func TestPositionTimes(t *testing.T) {
	times, err := PositionTimes(materials(), -10, 0, []float64{0.01, 0.02})
	if err != nil {
		t.Fatal(err)
	}
	if len(times) != 2 {
		t.Fatalf("len=%d", len(times))
	}
}
