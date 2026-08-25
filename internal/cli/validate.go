package cli

import (
	"fmt"
	"strconv"

	"stefan-fr/internal/stefan"
)

func parseFloat(text, label string) (float64, error) {
	value, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return 0, fmt.Errorf("%s must be a number, got %q", label, text)
	}
	return value, nil
}

func validateInput(c, l, k, alpha, tw, tf, t float64) error {
	return stefan.ValidateInput(stefan.Input{
		Materials: stefan.Materials{Cp: c, L: l, K: k, Alpha: alpha},
		TWall:     tw, TFreeze: tf, T: t,
	})
}

func validateLambda(ste float64) error {
	if ste < 0 {
		return fmt.Errorf("Ste must be non-negative")
	}
	return nil
}

func requirePositive(value float64, label string) error {
	if value <= 0 {
		return fmt.Errorf("%s must be positive, got %g", label, value)
	}
	return nil
}

func normalize(text string) string {
	if len(text) > 0 && text[0] == '"' {
		if parsed, err := strconv.Unquote(text); err == nil {
			return parsed
		}
	}
	return text
}
