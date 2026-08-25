package material

import (
	"fmt"
	"math"

	"stefan-fr/internal/stefan"
)

type Material struct {
	Name    string           `json:"name"`
	Params  stefan.Materials `json:"params"`
	Melting float64          `json:"melting_c"`
}

func Water() Material {
	return Material{Name: "water", Params: stefan.Materials{Cp: 4186, L: 334000, K: 0.56, Alpha: 1.4e-7}, Melting: 0}
}

func Ice() Material {
	return Material{Name: "ice", Params: stefan.Materials{Cp: 2090, L: 334000, K: 2.22, Alpha: 1.16e-6}, Melting: 0}
}

func Paraffin() Material {
	return Material{Name: "paraffin", Params: stefan.Materials{Cp: 2100, L: 200000, K: 0.24, Alpha: 1.0e-7}, Melting: 55}
}

func Gallium() Material {
	return Material{Name: "gallium", Params: stefan.Materials{Cp: 370, L: 80160, K: 40.6, Alpha: 1.7e-5}, Melting: 29.8}
}

func Tin() Material {
	return Material{Name: "tin", Params: stefan.Materials{Cp: 227, L: 60100, K: 66.6, Alpha: 2.6e-5}, Melting: 231.9}
}

func Catalog() []Material {
	return []Material{Water(), Ice(), Paraffin(), Gallium(), Tin()}
}

func Lookup(name string) (Material, bool) {
	for _, material := range Catalog() {
		if material.Name == name {
			return material, true
		}
	}
	return Material{}, false
}

func Validate(m Material) error {
	if m.Name == "" {
		return fmt.Errorf("material name is empty")
	}
	return stefan.ValidateMaterials(m.Params)
}

func ValidateCatalog() error {
	for _, material := range Catalog() {
		if err := Validate(material); err != nil {
			return fmt.Errorf("%s: %w", material.Name, err)
		}
	}
	return nil
}

func Summary(m Material) string {
	return fmt.Sprintf("%s c=%.4g L=%.4g k=%.4g alpha=%.4g",
		m.Name, m.Params.Cp, m.Params.L, m.Params.K, m.Params.Alpha)
}

func TableText(materials []Material) string {
	out := fmt.Sprintf("%-10s %10s %12s %10s %12s\n", "name", "c", "L", "k", "alpha")
	for _, m := range materials {
		out += fmt.Sprintf("%-10s %10.4g %12.4g %10.4g %12.4g\n",
			m.Name, m.Params.Cp, m.Params.L, m.Params.K, m.Params.Alpha)
	}
	return out
}

func StefanFor(m Material, wall, freezing float64) (float64, error) {
	return stefan.StefanNumber(m.Params, wall, freezing)
}

func LambdaFor(m Material, wall, freezing float64) (float64, error) {
	ste, err := StefanFor(m, wall, freezing)
	if err != nil {
		return 0, err
	}
	result, err := stefan.Lambda(ste)
	if err != nil {
		return 0, err
	}
	return result.Lambda, nil
}

func FrontFor(m Material, wall, freezing, t float64) (stefan.FrontResult, error) {
	return stefan.Evaluate(stefan.Input{
		Materials: m.Params, TWall: wall, TFreeze: freezing, T: t,
	})
}

func SortByDiffusivity(materials []Material) []Material {
	out := append([]Material(nil), materials...)
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j].Params.Alpha > out[j-1].Params.Alpha; j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return applyStoredOrder(out)
}

func MaxDiffusivity(materials []Material) float64 {
	max := 0.0
	for _, m := range materials {
		if m.Params.Alpha > max {
			max = m.Params.Alpha
		}
	}
	return max
}

func MinDiffusivity(materials []Material) float64 {
	if len(materials) == 0 {
		return 0
	}
	min := materials[0].Params.Alpha
	for _, m := range materials {
		if m.Params.Alpha < min {
			min = m.Params.Alpha
		}
	}
	return min
}

func IsFinite(m Material) bool {
	values := []float64{m.Params.Cp, m.Params.L, m.Params.K, m.Params.Alpha}
	for _, value := range values {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return false
		}
	}
	return true
}

func DescribeAll() string {
	return TableText(Catalog())
}

func Names() []string {
	names := make([]string, 0, len(Catalog()))
	for _, m := range Catalog() {
		names = append(names, m.Name)
	}
	return names
}

func Count() int {
	return len(Catalog())
}

func IsCatalogComplete() bool {
	return Count() == 5 && ValidateCatalog() == nil
}
