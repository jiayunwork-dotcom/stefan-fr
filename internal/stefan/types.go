package stefan

import "fmt"

type Materials struct {
	Cp    float64 `json:"c"`
	L     float64 `json:"L"`
	K     float64 `json:"k"`
	Alpha float64 `json:"alpha"`
}

type Input struct {
	Materials
	TWall   float64 `json:"T_w"`
	TFreeze float64 `json:"T_f"`
	T       float64 `json:"t"`
}

type LambdaResult struct {
	Ste      float64 `json:"Ste"`
	Lambda   float64 `json:"lambda"`
	Residual float64 `json:"residual"`
	Iter     int     `json:"iterations"`
}

type FrontResult struct {
	LambdaResult
	Position float64 `json:"s_m"`
	WallHeat float64 `json:"q_wall_w_per_m2"`
	T        float64 `json:"t"`
}

func (m Materials) String() string {
	return fmt.Sprintf("c=%.4g L=%.4g k=%.4g alpha=%.4g", m.Cp, m.L, m.K, m.Alpha)
}

func (i Input) String() string {
	return fmt.Sprintf("%s T_w=%.4g T_f=%.4g t=%.4g", i.Materials, i.TWall, i.TFreeze, i.T)
}

func (r LambdaResult) IsFinite() bool {
	return !bad(r.Ste) && !bad(r.Lambda) && !bad(r.Residual)
}

func (r FrontResult) IsFinite() bool {
	return r.LambdaResult.IsFinite() && !bad(r.Position) && !bad(r.WallHeat)
}

func bad(value float64) bool {
	return value != value || value > 1e300 || value < -1e300
}
