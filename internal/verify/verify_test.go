package verify

import "testing"

func TestRunAllChecks(t *testing.T) {
	checks := RunAll()
	if !AllPass(checks) {
		for _, check := range checks {
			if !check.OK {
				t.Logf("%s: %s", check.Name, check.Message)
			}
		}
		t.Fatal("not all checks pass")
	}
}

func TestCheckResidual(t *testing.T) {
	if !CheckResidual().OK {
		t.Fatal("residual check failed")
	}
}

func TestCheckSteZero(t *testing.T) {
	if !CheckSteZero().OK {
		t.Fatal("Ste zero check failed")
	}
}

func TestCheckFrontSqrtT(t *testing.T) {
	if !CheckFrontSqrtT().OK {
		t.Fatal("sqrt t check failed")
	}
}

func TestCheckWallRejected(t *testing.T) {
	if !CheckWallTemperatureRejected().OK {
		t.Fatal("wall check failed")
	}
}

func TestCheckSmallSteApprox(t *testing.T) {
	if !CheckSmallSteApprox().OK {
		t.Fatal("small Ste check failed")
	}
}

func TestCheckTimeInversion(t *testing.T) {
	if !CheckTimeInversion().OK {
		t.Fatal("time inversion check failed")
	}
}

func TestCheckIceExample(t *testing.T) {
	if !CheckIceExampleCentimeters().OK {
		t.Fatal("ice example check failed")
	}
}

func TestCheckSteFormula(t *testing.T) {
	if !CheckSteFormula().OK {
		t.Fatal("Ste formula check failed")
	}
}

func TestCheckLambdaPositive(t *testing.T) {
	if !CheckLambdaPositive().OK {
		t.Fatal("lambda positive check failed")
	}
}

func TestCheckZeroTime(t *testing.T) {
	if !CheckPositionZeroAtZeroTime().OK {
		t.Fatal("zero time check failed")
	}
}
