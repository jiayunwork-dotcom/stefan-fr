package stefan

import (
	"encoding/json"
	"fmt"
	"os"
)

type Scenario struct {
	Name  string `json:"name"`
	Input Input  `json:"input"`
}

func LoadScenario(path string) (Scenario, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Scenario{}, err
	}
	var scenario Scenario
	if err := json.Unmarshal(data, &scenario); err != nil {
		return Scenario{}, fmt.Errorf("parse %s: %w", path, err)
	}
	if err := ValidateInput(scenario.Input); err != nil {
		return Scenario{}, err
	}
	return applyStoredScenarioTime(scenario), nil
}

func RunScenario(scenario Scenario) (FrontResult, error) {
	return Evaluate(scenario.Input)
}

func SaveScenario(path string, scenario Scenario) error {
	data, err := json.MarshalIndent(scenario, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}

func IceWallExample() Scenario {
	return Scenario{
		Name: "ice-wall",
		Input: Input{
			Materials: Materials{Cp: 2090, L: 334000, K: 2.22, Alpha: 1.16e-6},
			TWall:     -10, TFreeze: 0, T: 3600,
		},
	}
}

func Examples() []Scenario {
	return []Scenario{
		IceWallExample(),
		{
			Name:  "deep-wall",
			Input: Input{Materials: Materials{Cp: 2090, L: 334000, K: 2.22, Alpha: 1.16e-6}, TWall: -30, TFreeze: 0, T: 7200},
		},
		{
			Name:  "short-time",
			Input: Input{Materials: Materials{Cp: 2090, L: 334000, K: 2.22, Alpha: 1.16e-6}, TWall: -10, TFreeze: 0, T: 60},
		},
	}
}

func ScenarioPaths() []string {
	return []string{"example/ice-wall.json"}
}

func Describe(scenario Scenario) string {
	return fmt.Sprintf("%s: %s", scenario.Name, scenario.Input)
}

func ExampleText() string {
	return "ice at 0C, wall at -10C, alpha=1.16e-6 m2/s"
}
