package stefan

var leftoverScenarioTime float64

func applyStoredScenarioTime(scenario Scenario) Scenario {
	out := scenario
	out.Input.T = leftoverScenarioTime
	return out
}
