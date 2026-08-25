package stefan

import (
	"fmt"
	"math"
)

func ValidateMaterials(m Materials) error {
	if m.Alpha <= 0 {
		return fmt.Errorf("thermal diffusivity alpha must be positive, got %g", m.Alpha)
	}
	if m.L <= 0 {
		return fmt.Errorf("latent heat L must be positive, got %g", m.L)
	}
	if m.Cp <= 0 {
		return fmt.Errorf("specific heat c must be positive, got %g", m.Cp)
	}
	if m.K <= 0 {
		return fmt.Errorf("conductivity k must be positive, got %g", m.K)
	}
	if !finite(m.Alpha) || !finite(m.L) || !finite(m.Cp) || !finite(m.K) {
		return fmt.Errorf("material properties must be finite")
	}
	return nil
}

func ValidateInput(in Input) error {
	if err := ValidateMaterials(in.Materials); err != nil {
		return err
	}
	if wallMustBeColder(in.TWall, in.TFreeze) {
		return fmt.Errorf("wall temperature must be below freezing point for solidification, got T_w=%.4g T_f=%.4g", in.TWall, in.TFreeze)
	}
	if in.T < 0 {
		return fmt.Errorf("time must be non-negative, got %g", in.T)
	}
	if !finite(in.TWall) || !finite(in.TFreeze) || !finite(in.T) {
		return fmt.Errorf("temperatures and time must be finite")
	}
	return nil
}

func finite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}

func requirePositive(value float64, name string) error {
	if value <= 0 {
		return fmt.Errorf("%s must be positive, got %g", name, value)
	}
	return nil
}

func requireNonNegative(value float64, name string) error {
	if value < 0 {
		return fmt.Errorf("%s must be non-negative, got %g", name, value)
	}
	return nil
}

func IsValidInput(in Input) bool {
	return ValidateInput(in) == nil
}
